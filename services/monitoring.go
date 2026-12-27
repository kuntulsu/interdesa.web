package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	probing "github.com/prometheus-community/pro-bing"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Monitoring struct {
	router routerClient
}

type CustomerMonitoring struct {
	Radius   RadiusMonitoring   `json:"radius"`
	MikroTik MikroTikMonitoring `json:"mikrotik"`
}

type RadiusMonitoring struct {
	State            string     `json:"state"`
	Username         string     `json:"username,omitempty"`
	Address          string     `json:"address,omitempty"`
	CallerID         string     `json:"caller_id,omitempty"`
	SessionID        string     `json:"session_id,omitempty"`
	StartedAt        *time.Time `json:"started_at,omitempty"`
	LastAccountingAt *time.Time `json:"last_accounting_at,omitempty"`
	UploadBytes      int64      `json:"upload_bytes"`
	DownloadBytes    int64      `json:"download_bytes"`
}

type RadiusConnection struct {
	SessionID      string     `json:"session_id" db:"acctsessionid"`
	StartedAt      *time.Time `json:"started_at" db:"acctstarttime"`
	StoppedAt      *time.Time `json:"stopped_at" db:"acctstoptime"`
	Duration       int64      `json:"duration" db:"acctsessiontime"`
	Address        *string    `json:"address" db:"framedipaddress"`
	CallerID       *string    `json:"caller_id" db:"callingstationid"`
	UploadBytes    int64      `json:"upload_bytes" db:"acctinputoctets"`
	DownloadBytes  int64      `json:"download_bytes" db:"acctoutputoctets"`
	TerminateCause *string    `json:"terminate_cause" db:"acctterminatecause"`
}

type MikroTikMonitoring struct {
	State         string   `json:"state"`
	Username      string   `json:"username,omitempty"`
	Address       string   `json:"address,omitempty"`
	LatencyMS     *float64 `json:"latency_ms,omitempty"`
	CallerID      string   `json:"caller_id,omitempty"`
	SessionID     string   `json:"session_id,omitempty"`
	Uptime        string   `json:"uptime,omitempty"`
	UploadBytes   int64    `json:"upload_bytes"`
	DownloadBytes int64    `json:"download_bytes"`
}

type routerClient struct {
	baseURL  string
	username string
	password string
	client   *http.Client
}

type routerSession struct {
	Name      string `json:"name"`
	Service   string `json:"service"`
	Address   string `json:"address"`
	CallerID  string `json:"caller-id"`
	SessionID string `json:"session-id"`
	Uptime    string `json:"uptime"`
}

type routerInterfaceTraffic struct {
	Name    string          `json:"name"`
	RXBytes json.RawMessage `json:"rx-byte"`
	TXBytes json.RawMessage `json:"tx-byte"`
}

type radiusAccountingRecord struct {
	SessionID     *string    `json:"session_id" db:"acctsessionid"`
	StartedAt     *time.Time `json:"started_at" db:"acctstarttime"`
	UpdatedAt     *time.Time `json:"updated_at" db:"acctupdatetime"`
	Address       *string    `json:"address" db:"framedipaddress"`
	CallerID      *string    `json:"caller_id" db:"callingstationid"`
	UploadBytes   *int64     `json:"upload_bytes" db:"acctinputoctets"`
	DownloadBytes *int64     `json:"download_bytes" db:"acctoutputoctets"`
}

func newMonitoring(env *config.Env) *Monitoring {
	return &Monitoring{
		router: routerClient{
			baseURL:  routerBaseURL(env.String("MIKROTIK_HOST", ""), env.Int("MIKROTIK_REST_PORT", 80)),
			username: env.String("MIKROTIK_USERNAME", ""),
			password: env.String("MIKROTIK_PASSWORD", ""),
			client:   &http.Client{Timeout: 5 * time.Second},
		},
	}
}

func (m *Monitoring) Customer(ctx context.Context, customer *models.Customer) CustomerMonitoring {
	result := CustomerMonitoring{
		Radius:   RadiusMonitoring{State: "not_linked"},
		MikroTik: MikroTikMonitoring{State: "not_linked"},
	}
	if customer == nil || customer.RadiusID == nil {
		return result
	}
	if m == nil {
		slog.WarnContext(ctx, "Customer monitoring service is unavailable")
		result.Radius.State = "unavailable"
		result.MikroTik.State = "unavailable"
		return result
	}

	radiusCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	radiusContext := db.Connection(radiusCtx, "radius")
	slog.DebugContext(radiusContext, "Looking up customer RADIUS account")
	radiusCheck, err := model.Related[models.RadiusCheck](customer, "radius_check").First(radiusContext)
	if err != nil {
		var missing *db.NotFoundError
		if errors.As(err, &missing) {
			slog.DebugContext(radiusContext, "Customer has no matching RADIUS radcheck record")
			return result
		}
		slog.WarnContext(radiusContext, "RADIUS radcheck lookup failed", "stage", "lookup_radcheck", "error", err)
		result.Radius.State = "unavailable"
		result.MikroTik.State = "unavailable"
		return result
	}

	result.Radius = m.radiusStatus(radiusContext, radiusCheck.Username)
	result.MikroTik = m.routerStatus(radiusContext, radiusCheck.Username)
	slog.DebugContext(radiusContext, "Customer monitoring completed", "radius_state", result.Radius.State, "mikrotik_state", result.MikroTik.State)

	return result
}

func (m *Monitoring) RadiusAccounts(ctx context.Context) ([]models.RadiusCheck, error) {
	accounts, err := model.Query[models.RadiusCheck]().
		OrderBy("username").
		OrderBy("id").
		Get(db.Connection(ctx, "radius"))
	if err != nil {
		slog.WarnContext(ctx, "RADIUS account list query failed", "stage", "list_radcheck", "error", err)
		return nil, err
	}

	slog.DebugContext(ctx, "Loaded RADIUS account options", "count", len(accounts))
	return accounts, nil
}

func (m *Monitoring) RadiusConnectionHistory(ctx context.Context, username string) ([]RadiusConnection, error) {
	connections, err := db.Select[RadiusConnection](db.Connection(ctx, "radius"), `
		SELECT acctsessionid, acctstarttime, acctstoptime, COALESCE(acctsessiontime, 0) AS acctsessiontime,
			framedipaddress, callingstationid, COALESCE(acctinputoctets, 0) AS acctinputoctets,
			COALESCE(acctoutputoctets, 0) AS acctoutputoctets, acctterminatecause
		FROM radacct
		WHERE username = ?
		ORDER BY acctstarttime DESC, acctsessionid DESC
		LIMIT 20`, username)
	if err != nil {
		slog.WarnContext(ctx, "RADIUS connection history query failed", "stage", "connection_history", "error", err)
		return nil, fmt.Errorf("load RADIUS connection history: %w", err)
	}

	return connections, nil
}

func (m *Monitoring) RadiusAccountExists(ctx context.Context, radiusID int64) (bool, error) {
	_, err := model.Query[models.RadiusCheck]().Find(db.Connection(ctx, "radius"), radiusID)
	var missing *db.NotFoundError
	if errors.As(err, &missing) {
		slog.DebugContext(ctx, "RADIUS account validation found no radcheck record")
		return false, nil
	}
	if err != nil {
		slog.WarnContext(ctx, "RADIUS account validation query failed", "stage", "validate_radcheck", "error", err)
		return false, fmt.Errorf("check RADIUS account: %w", err)
	}

	return true, nil
}

func (m *Monitoring) radiusStatus(ctx context.Context, username string) RadiusMonitoring {
	status := RadiusMonitoring{State: "offline", Username: username}
	const sessionQuery = `
		SELECT acctsessionid, acctstarttime, acctupdatetime, framedipaddress,
			callingstationid, acctinputoctets, acctoutputoctets
		FROM radacct
		WHERE username = ? AND acctstoptime IS NULL
		ORDER BY acctstarttime DESC
		LIMIT 1`
	found, err := scanRadiusSession(ctx, sessionQuery, username, &status)
	if err != nil {
		slog.WarnContext(ctx, "RADIUS active accounting query failed", "stage", "active_radacct", "error", err)
		status.State = "unavailable"
		return status
	}
	if !found {
		slog.DebugContext(ctx, "No active RADIUS accounting row; checking latest session", "stage", "active_radacct")
		const latestQuery = `
			SELECT acctsessionid, acctstarttime, acctupdatetime, framedipaddress,
				callingstationid, acctinputoctets, acctoutputoctets
			FROM radacct
			WHERE username = ?
			ORDER BY acctstarttime DESC
			LIMIT 1`
		found, err := scanRadiusSession(ctx, latestQuery, username, &status)
		if err != nil {
			slog.WarnContext(ctx, "RADIUS latest accounting query failed", "stage", "latest_radacct", "error", err)
			status.State = "unavailable"
			return status
		}
		if !found {
			slog.DebugContext(ctx, "No RADIUS accounting history found", "stage", "latest_radacct")
			return status
		}
		return status
	}
	status.State = "online"

	return status
}

func scanRadiusSession(ctx context.Context, query, username string, status *RadiusMonitoring) (bool, error) {
	records, err := db.Select[radiusAccountingRecord](ctx, query, username)
	if err != nil {
		return false, err
	}
	if len(records) == 0 {
		return false, nil
	}

	record := records[0]
	if record.SessionID != nil {
		status.SessionID = *record.SessionID
	}
	if record.Address != nil {
		status.Address = *record.Address
	}
	if record.CallerID != nil {
		status.CallerID = *record.CallerID
	}
	if record.UploadBytes != nil {
		status.UploadBytes = *record.UploadBytes
	}
	if record.DownloadBytes != nil {
		status.DownloadBytes = *record.DownloadBytes
	}
	if record.StartedAt != nil {
		status.StartedAt = record.StartedAt
	}
	if record.UpdatedAt != nil {
		status.LastAccountingAt = record.UpdatedAt
	}

	return true, nil
}

func (m *Monitoring) routerStatus(ctx context.Context, username string) MikroTikMonitoring {
	status := MikroTikMonitoring{State: "unavailable", Username: username}
	if m.router.baseURL == "" || m.router.username == "" || m.router.password == "" {
		slog.WarnContext(ctx, "MikroTik REST configuration is incomplete",
			"host_configured", m.router.baseURL != "",
			"username_configured", m.router.username != "",
			"password_configured", m.router.password != "",
		)
		return status
	}

	var sessions []routerSession
	body := map[string]any{
		".proplist": "name,service,address,caller-id,session-id,uptime",
		".query":    []string{"name=" + username},
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		slog.WarnContext(ctx, "Could not encode MikroTik REST request", "stage", "encode_request", "error", err)
		return status
	}
	endpoint := strings.TrimRight(m.router.baseURL, "/") + "/ppp/active/print"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(encoded)))
	if err != nil {
		slog.WarnContext(ctx, "Could not build MikroTik REST request", "stage", "build_request", "error", err)
		return status
	}
	request.SetBasicAuth(m.router.username, m.router.password)
	request.Header.Set("Content-Type", "application/json")

	response, err := m.router.client.Do(request)
	if err != nil {
		slog.WarnContext(ctx, "MikroTik REST request failed", "stage", "send_request", "error", err)
		return status
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		slog.WarnContext(ctx, "Could not read MikroTik REST response", "stage", "read_response", "status", response.StatusCode, "error", err)
		return status
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		slog.WarnContext(ctx, "MikroTik REST returned an unsuccessful status",
			"stage", "http_response",
			"status", response.StatusCode,
			"response_body", truncateLogValue(responseBody, 2048),
		)
		return status
	}
	if err := json.Unmarshal(responseBody, &sessions); err != nil {
		slog.WarnContext(ctx, "Could not decode MikroTik PPP session response",
			"stage", "decode_response",
			"status", response.StatusCode,
			"response_body", truncateLogValue(responseBody, 2048),
			"error", err,
		)
		return status
	}
	if len(sessions) == 0 {
		slog.DebugContext(ctx, "MikroTik reports no active PPP session", "stage", "active_ppp_lookup")
		status.State = "offline"
		return status
	}

	session := sessions[0]
	status.State = "online"
	status.Username = session.Name
	status.Address = session.Address
	status.CallerID = session.CallerID
	status.SessionID = session.SessionID
	status.Uptime = session.Uptime
	if err := m.routerInterfaceCounters(ctx, session, &status); err != nil {
		slog.WarnContext(ctx, "MikroTik PPP interface counters could not be loaded", "stage", "interface_counters", "service", session.Service, "error", err)
	}
	latency, err := pingAssignedAddress(ctx, session.Address)
	if err != nil {
		slog.WarnContext(ctx, "Could not ping the assigned customer IP from the application", "stage", "customer_ping", "error", err)
	} else {
		status.LatencyMS = latency
	}
	slog.DebugContext(ctx, "MikroTik active PPP session found", "stage", "active_ppp_lookup", "service", session.Service, "upload_bytes", status.UploadBytes, "download_bytes", status.DownloadBytes, "latency_ms", status.LatencyMS)

	return status
}

func pingAssignedAddress(ctx context.Context, address string) (*float64, error) {
	target := net.ParseIP(strings.TrimSpace(address))
	if target == nil {
		return nil, fmt.Errorf("assigned address %q is not a valid IP address", address)
	}

	pinger, err := probing.NewPinger(target.String())
	if err != nil {
		return nil, fmt.Errorf("create ICMP pinger: %w", err)
	}
	pinger.SetPrivileged(true)

	pinger.Count = 1
	pinger.Interval = 100 * time.Millisecond
	pinger.Timeout = time.Second
	pingContext, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer cancel()
	if err := pinger.RunWithContext(pingContext); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return nil, fmt.Errorf("run ICMP ping: %w", err)
	}

	statistics := pinger.Statistics()
	if statistics.PacketsRecv == 0 {
		return nil, nil
	}

	latency := float64(statistics.AvgRtt) / float64(time.Millisecond)
	return &latency, nil
}

func (m *Monitoring) routerInterfaceCounters(ctx context.Context, session routerSession, status *MikroTikMonitoring) error {
	interfaceName := "<" + session.Service + "-" + session.Name + ">"
	if strings.TrimSpace(session.Service) == "" {
		interfaceName = session.Name
	}

	body, err := json.Marshal(map[string]any{
		".proplist": []string{"name", "rx-byte", "tx-byte"},
		".query":    []string{"name=" + interfaceName},
	})
	if err != nil {
		return fmt.Errorf("encode interface request: %w", err)
	}

	endpoint := strings.TrimRight(m.router.baseURL, "/") + "/interface/print"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("build interface request: %w", err)
	}
	request.SetBasicAuth(m.router.username, m.router.password)
	request.Header.Set("Content-Type", "application/json")

	response, err := m.router.client.Do(request)
	if err != nil {
		return fmt.Errorf("send interface request: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read interface response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("interface request returned status %d: %s", response.StatusCode, truncateLogValue(responseBody, 2048))
	}

	var interfaces []routerInterfaceTraffic
	if err := json.Unmarshal(responseBody, &interfaces); err != nil {
		return fmt.Errorf("decode interface response: %w", err)
	}
	if len(interfaces) == 0 {
		return fmt.Errorf("no interface found for PPP session %q", interfaceName)
	}

	status.UploadBytes, err = parseRouterCounter(interfaces[0].RXBytes)
	if err != nil {
		return fmt.Errorf("parse interface receive counter: %w", err)
	}
	status.DownloadBytes, err = parseRouterCounter(interfaces[0].TXBytes)
	if err != nil {
		return fmt.Errorf("parse interface transmit counter: %w", err)
	}

	return nil
}

func parseRouterCounter(value json.RawMessage) (int64, error) {
	var text string
	if err := json.Unmarshal(value, &text); err != nil {
		text = string(value)
	}
	counter, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid byte counter %q: %w", text, err)
	}

	return counter, nil
}

func truncateLogValue(value []byte, limit int) string {
	text := strings.TrimSpace(string(value))
	if len(text) <= limit {
		return text
	}

	return text[:limit] + "…"
}

func routerBaseURL(host string, port int) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}

	var baseURL string
	if strings.Contains(host, "://") {
		parsed, err := url.Parse(host)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return ""
		}
		baseURL = strings.TrimRight(parsed.String(), "/")
	} else {
		scheme := "http"
		if port == 443 {
			scheme = "https"
		}
		address := host
		if _, _, err := net.SplitHostPort(host); err != nil {
			address = net.JoinHostPort(host, strconv.Itoa(port))
		}
		baseURL = scheme + "://" + address
	}

	baseURL = strings.TrimRight(baseURL, "/")
	if !strings.HasSuffix(baseURL, "/rest") {
		baseURL += "/rest"
	}

	return baseURL
}

func radiusDatabaseURL(env *config.Env) (string, error) {
	database := strings.TrimSpace(env.String("RADIUS_DB", ""))
	if strings.Contains(database, "://") {
		return database, nil
	}
	host := strings.TrimSpace(env.String("RADIUS_HOST", ""))
	username := env.String("RADIUS_USERNAME", "")
	password := env.String("RADIUS_PASSWORD", "")
	port := env.Int("RADIUS_PORT", 5432)
	databaseType := strings.ToLower(strings.TrimSpace(env.String("RADIUS_DB_TYPE", "postgres")))
	if database == "" || host == "" || username == "" || password == "" {
		return "", errors.New("RADIUS database settings are incomplete")
	}
	if databaseType != "postgres" && databaseType != "postgresql" {
		return "", fmt.Errorf("unsupported RADIUS database type %q", databaseType)
	}

	return (&url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(username, password),
		Host:   net.JoinHostPort(host, strconv.Itoa(port)),
		Path:   "/" + database,
	}).String(), nil
}

func RadiusConnectionURL(env *config.Env) string {
	databaseURL, err := radiusDatabaseURL(env)
	if err != nil {
		return ""
	}

	return databaseURL
}

package network

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NodeForm struct {
	ID            *int64   `json:"id"`
	Kind          string   `json:"kind"`
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	ParentSFPID   *int64   `json:"parent_sfp_id"`
	ParentODCID   *int64   `json:"parent_odc_id"`
	SFPID         *int64   `json:"sfp_id"`
	ODCID         *int64   `json:"odc_id"`
	DeviceName    *string  `json:"device_name"`
	PortName      *string  `json:"port_name"`
	PortCapacity  *int64   `json:"port_capacity"`
	SplitterRatio *string  `json:"splitter_ratio"`
	Address       *string  `json:"address"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	Notes         *string  `json:"notes"`
}

func (f *NodeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required),
		rule.Field(&f.Code, rule.Required, rule.Max(100)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

type Endpoint struct {
	Type string `json:"type"`
	ID   int64  `json:"id"`
}

type GeoJSONLine struct {
	Type        string      `json:"type"`
	Coordinates [][]float64 `json:"coordinates"`
}

type LinkForm struct {
	Name     string      `json:"name"`
	From     Endpoint    `json:"from"`
	To       Endpoint    `json:"to"`
	Geometry GeoJSONLine `json:"geometry"`
	Notes    *string     `json:"notes"`
}

type NetworkCustomer struct {
	ID        int64    `json:"id"`
	Name      string   `json:"name"`
	Address   string   `json:"address"`
	ODPID     *int64   `json:"odp_id" db:"odp_id"`
	ODPPort   *string  `json:"odp_port" db:"odp_port"`
	RadiusID  *int64   `json:"radius_id" db:"radius_id"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	Online    *bool    `json:"online"`
}

type RadiusAccountStatus struct {
	ID     int64 `db:"id"`
	Online int64 `db:"online"`
}

func Index(r *web.Request) *web.Response {
	sfps, err := db.Select[models.SFP](r, "SELECT * FROM sfps ORDER BY code")
	if err != nil {
		return web.Fail(err)
	}
	odcs, err := db.Select[models.ODC](r, "SELECT * FROM odcs ORDER BY code")
	if err != nil {
		return web.Fail(err)
	}
	odps, err := db.Select[models.ODP](r, "SELECT * FROM odps ORDER BY code")
	if err != nil {
		return web.Fail(err)
	}
	customers, err := db.Select[NetworkCustomer](r, "SELECT id, name, address, odp_id, odp_port, radius_id, latitude, longitude FROM customers ORDER BY name")
	if err != nil {
		return web.Fail(err)
	}
	radiusStatusAvailable := true
	radiusStatuses, err := db.Select[RadiusAccountStatus](db.Connection(r, "radius"), `
		SELECT rc.id, CASE WHEN COUNT(ra.acctsessionid) > 0 THEN 1 ELSE 0 END AS online
		FROM radcheck rc
		LEFT JOIN radacct ra ON ra.username = rc.username AND ra.acctstoptime IS NULL
		GROUP BY rc.id`)
	if err != nil {
		radiusStatusAvailable = false
	} else {
		onlineByRadiusID := make(map[int64]bool, len(radiusStatuses))
		for _, status := range radiusStatuses {
			onlineByRadiusID[status.ID] = status.Online > 0
		}
		for i := range customers {
			if customers[i].RadiusID == nil {
				offline := false
				customers[i].Online = &offline
				continue
			}
			online := onlineByRadiusID[*customers[i].RadiusID]
			customers[i].Online = &online
		}
	}
	links, err := db.Select[models.NetworkLink](r, "SELECT * FROM network_links ORDER BY name")
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Network/Index", inertia.Props{
		"sfps": sfps, "odcs": odcs, "odps": odps, "customers": customers, "links": links,
		"radius_status_available": radiusStatusAvailable,
	})
}

func StoreNode(r *web.Request) *web.Response {
	form, err := r.Validate[NodeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Kind != "sfp" && form.Kind != "odc" && form.Kind != "odp" {
		return web.Fail(fmt.Errorf("choose an SFP, ODC, or ODP node type"))
	}
	if err := validateCoordinates(form.Latitude, form.Longitude); err != nil {
		return web.Fail(err)
	}
	if err := validateNodeParent(r, form); err != nil {
		return web.Fail(err)
	}
	switch form.Kind {
	case "sfp":
		node := models.SFP{Code: form.Code, Name: form.Name, DeviceName: form.DeviceName, PortName: form.PortName, Latitude: form.Latitude, Longitude: form.Longitude, Notes: form.Notes}
		if form.ID == nil {
			err = model.Create(r, &node)
		} else {
			node.ID = *form.ID
			err = model.Update(r, &node, db.Values{"code": form.Code, "name": form.Name, "device_name": form.DeviceName, "port_name": form.PortName, "latitude": form.Latitude, "longitude": form.Longitude, "notes": form.Notes})
		}
	case "odc":
		node := models.ODC{Code: form.Code, Name: form.Name, ParentSFPID: form.ParentSFPID, ParentODCID: form.ParentODCID, Latitude: form.Latitude, Longitude: form.Longitude, PortCapacity: form.PortCapacity, Address: form.Address, Notes: form.Notes}
		if form.ID == nil {
			err = model.Create(r, &node)
		} else {
			node.ID = *form.ID
			err = model.Update(r, &node, db.Values{"code": form.Code, "name": form.Name, "parent_sfp_id": form.ParentSFPID, "parent_odc_id": form.ParentODCID, "latitude": form.Latitude, "longitude": form.Longitude, "port_capacity": form.PortCapacity, "address": form.Address, "notes": form.Notes})
		}
	case "odp":
		node := models.ODP{Code: form.Code, Name: form.Name, SFPID: form.SFPID, ODCID: form.ODCID, Latitude: form.Latitude, Longitude: form.Longitude, PortCapacity: form.PortCapacity, SplitterRatio: form.SplitterRatio, Address: form.Address, Notes: form.Notes}
		if form.ID == nil {
			err = model.Create(r, &node)
		} else {
			node.ID = *form.ID
			err = model.Update(r, &node, db.Values{"code": form.Code, "name": form.Name, "sfp_id": form.SFPID, "odc_id": form.ODCID, "latitude": form.Latitude, "longitude": form.Longitude, "port_capacity": form.PortCapacity, "splitter_ratio": form.SplitterRatio, "address": form.Address, "notes": form.Notes})
		}
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("network.index")
}

func StoreLink(r *web.Request) *web.Response {
	form, err := r.Bind[LinkForm]()
	if err != nil {
		return linkFailure(r, "the submitted path data could not be read")
	}
	if strings.TrimSpace(form.Name) == "" || len(form.Name) > 255 {
		return linkFailure(r, "enter a path name no longer than 255 characters")
	}
	if form.From.ID == form.To.ID && form.From.Type == form.To.Type {
		return linkFailure(r, "choose two different nodes")
	}
	if err := validateEndpoint(r, form.From); err != nil {
		return linkFailure(r, "the starting node could not be found")
	}
	if err := validateEndpoint(r, form.To); err != nil {
		return linkFailure(r, "the ending node could not be found")
	}
	fromLatitude, fromLongitude, err := endpointCoordinates(r, form.From)
	if err != nil {
		return web.Fail(err)
	}
	if fromLatitude == nil || fromLongitude == nil {
		return linkFailure(r, "set coordinates for the starting node before adding a path")
	}
	toLatitude, toLongitude, err := endpointCoordinates(r, form.To)
	if err != nil {
		return web.Fail(err)
	}
	if toLatitude == nil || toLongitude == nil {
		return linkFailure(r, "set coordinates for the ending node before adding a path")
	}
	geometry := form.Geometry
	if geometry.Type != "LineString" || len(geometry.Coordinates) < 2 {
		return linkFailure(r, "draw a path with at least two route points")
	}
	for _, point := range geometry.Coordinates {
		if len(point) < 2 || math.Abs(point[0]) > 180 || math.Abs(point[1]) > 90 {
			return linkFailure(r, "the route contains invalid coordinates")
		}
	}
	geometry.Coordinates[0] = []float64{*fromLongitude, *fromLatitude}
	geometry.Coordinates[len(geometry.Coordinates)-1] = []float64{*toLongitude, *toLatitude}
	encoded, err := json.Marshal(geometry)
	if err != nil {
		return web.Fail(err)
	}
	link := models.NetworkLink{Name: form.Name, Geometry: string(encoded), Notes: form.Notes}
	setEndpoint(&link, "from", form.From)
	setEndpoint(&link, "to", form.To)
	if _, err := db.Exec(r, `INSERT INTO network_links
		(name, from_sfp_id, from_odc_id, from_odp_id, from_customer_id,
		 to_sfp_id, to_odc_id, to_odp_id, to_customer_id, geometry, notes,
		 created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		link.Name, link.FromSFPID, link.FromODCID, link.FromODPID, link.FromCustomerID,
		link.ToSFPID, link.ToODCID, link.ToODPID, link.ToCustomerID, link.Geometry, link.Notes); err != nil {
		slog.ErrorContext(r, "failed to save network path", "error", err)
		return linkFailure(r, "the database could not save the path; check the application log")
	}
	inertia.Flash(r, "status", "Network path saved.")
	return web.RedirectRoute("network.index")
}

func linkFailure(r *web.Request, message string) *web.Response {
	inertia.Flash(r, "status", "Path not saved: "+message+".")
	return web.RedirectRoute("network.index")
}

func DeleteLink(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.NetworkLink](r, "link")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &link); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("network.index")
}

func DestroySFP(r *web.Request) *web.Response {
	node, err := model.FromRoute[models.SFP](r, "sfp")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &node); err != nil {
		return web.Fail(fmt.Errorf("SFP is still referenced by network nodes or paths: %w", err))
	}
	return web.RedirectRoute("network.index")
}

func DestroyODC(r *web.Request) *web.Response {
	node, err := model.FromRoute[models.ODC](r, "odc")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &node); err != nil {
		return web.Fail(fmt.Errorf("ODC is still referenced by network nodes or paths: %w", err))
	}
	return web.RedirectRoute("network.index")
}

func DestroyODP(r *web.Request) *web.Response {
	node, err := model.FromRoute[models.ODP](r, "odp")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &node); err != nil {
		return web.Fail(fmt.Errorf("ODP is still referenced by customers or network paths: %w", err))
	}
	return web.RedirectRoute("network.index")
}

func validateCoordinates(latitude, longitude *float64) error {
	if (latitude == nil) != (longitude == nil) {
		return fmt.Errorf("latitude and longitude must both be provided")
	}
	if latitude != nil && (*latitude < -90 || *latitude > 90 || *longitude < -180 || *longitude > 180) {
		return fmt.Errorf("coordinates are outside valid latitude and longitude ranges")
	}
	return nil
}

func validateNodeParent(ctx context.Context, form NodeForm) error {
	switch form.Kind {
	case "odc":
		if (form.ParentSFPID == nil) == (form.ParentODCID == nil) {
			return fmt.Errorf("an ODC must have exactly one parent SFP or ODC")
		}
		if form.ParentSFPID != nil {
			_, err := model.Find[models.SFP](ctx, *form.ParentSFPID)
			return err
		}
		_, err := model.Find[models.ODC](ctx, *form.ParentODCID)
		if err != nil {
			return err
		}
		seen := make(map[int64]bool)
		parentID := form.ParentODCID
		for parentID != nil {
			if form.ID != nil && *parentID == *form.ID {
				return fmt.Errorf("an ODC cannot be nested beneath itself")
			}
			if seen[*parentID] {
				return fmt.Errorf("the selected ODC hierarchy already contains a cycle")
			}
			seen[*parentID] = true
			parent, err := model.Find[models.ODC](ctx, *parentID)
			if err != nil {
				return err
			}
			parentID = parent.ParentODCID
		}
		return nil
	case "odp":
		if (form.SFPID == nil) == (form.ODCID == nil) {
			return fmt.Errorf("an ODP must connect to exactly one SFP or ODC")
		}
		if form.SFPID != nil {
			_, err := model.Find[models.SFP](ctx, *form.SFPID)
			return err
		}
		_, err := model.Find[models.ODC](ctx, *form.ODCID)
		return err
	}
	return nil
}

func validateEndpoint(ctx context.Context, endpoint Endpoint) error {
	if endpoint.ID <= 0 {
		return fmt.Errorf("choose a valid node for each end of the path")
	}
	switch endpoint.Type {
	case "sfp":
		_, err := model.Find[models.SFP](ctx, endpoint.ID)
		return err
	case "odc":
		_, err := model.Find[models.ODC](ctx, endpoint.ID)
		return err
	case "odp":
		_, err := model.Find[models.ODP](ctx, endpoint.ID)
		return err
	case "customer":
		_, err := model.Find[models.Customer](ctx, endpoint.ID)
		return err
	default:
		return fmt.Errorf("unsupported network node type %q", endpoint.Type)
	}
}

func endpointCoordinates(ctx context.Context, endpoint Endpoint) (*float64, *float64, error) {
	switch endpoint.Type {
	case "sfp":
		node, err := model.Find[models.SFP](ctx, endpoint.ID)
		if err != nil {
			return nil, nil, err
		}
		return node.Latitude, node.Longitude, err
	case "odc":
		node, err := model.Find[models.ODC](ctx, endpoint.ID)
		if err != nil {
			return nil, nil, err
		}
		return node.Latitude, node.Longitude, err
	case "odp":
		node, err := model.Find[models.ODP](ctx, endpoint.ID)
		if err != nil {
			return nil, nil, err
		}
		return node.Latitude, node.Longitude, err
	case "customer":
		node, err := model.Find[models.Customer](ctx, endpoint.ID)
		if err != nil {
			return nil, nil, err
		}
		return node.Latitude, node.Longitude, err
	default:
		return nil, nil, fmt.Errorf("unsupported network node type %q", endpoint.Type)
	}
}

func setEndpoint(link *models.NetworkLink, side string, endpoint Endpoint) {
	var id *int64 = &endpoint.ID
	switch side + ":" + endpoint.Type {
	case "from:sfp":
		link.FromSFPID = id
	case "from:odc":
		link.FromODCID = id
	case "from:odp":
		link.FromODPID = id
	case "from:customer":
		link.FromCustomerID = id
	case "to:sfp":
		link.ToSFPID = id
	case "to:odc":
		link.ToODCID = id
	case "to:odp":
		link.ToODPID = id
	case "to:customer":
		link.ToCustomerID = id
	}
}

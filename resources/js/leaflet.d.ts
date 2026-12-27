declare module 'leaflet' {
    export type Map = any;
    export type Polyline = any;
    export type LatLngExpression = any;
    export function map(...args: any[]): any;
    export function tileLayer(...args: any[]): any;
    export function marker(...args: any[]): any;
    export function divIcon(...args: any[]): any;
    export function circleMarker(...args: any[]): any;
    export function polyline(...args: any[]): any;
    export function geoJSON(...args: any[]): any;
    export function latLngBounds(...args: any[]): any;
}

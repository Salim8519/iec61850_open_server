package terminalapi

import (
	"net/http"

	"studio-engine/internal/api"
	"studio-engine/internal/httpapi"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/terminal/serial"
)

// PortLister lists this PC's serial ports (serial.Ports with the system's options).
type PortLister func() ([]serial.PortInfo, error)

// WithPorts gives the area the serial port list; without it the list is empty.
func (a *Area) WithPorts(list PortLister) *Area {
	a.ports = list
	return a
}

func (a *Area) portRoutes() []api.Route {
	return []api.Route{{Method: http.MethodGet, Pattern: Prefix + "/ports", Handler: httpapi.Handle(a.listPorts)}}
}

// listPorts answers the serial ports with their USB names (TERM-44). A list the system cannot
// give is an empty list with the reason, so the dialog still takes a typed port name.
func (a *Area) listPorts(w http.ResponseWriter, _ *http.Request) error {
	out := pyjson.NewObject()
	ports := []any{}
	if a.ports != nil {
		list, err := a.ports()
		if err != nil {
			out.Set("problem", "Could not list the serial ports: "+err.Error())
		}
		for _, port := range list {
			item := pyjson.NewObject().Set("name", port.Name).Set("usb", port.USB)
			for _, field := range [][2]string{{"vid", port.VID}, {"pid", port.PID},
				{"serial_number", port.SerialNumber}, {"product", port.Product}} {
				if field[1] != "" {
					item.Set(field[0], field[1])
				}
			}
			ports = append(ports, item)
		}
	}
	httpapi.WriteJSON(w, http.StatusOK, out.Set("ports", ports))
	return nil
}

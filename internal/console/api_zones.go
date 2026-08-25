package console

import (
	"net/http"

	"cspplant/internal/ns"
)

func (s *Server) apiZones(w http.ResponseWriter, _ *http.Request) {
	zones := ns.AllZones()
	out := make([]map[string]string, 0, len(zones))
	for _, z := range zones {
		out = append(out, map[string]string{"key": z.Key(), "label": z.Label()})
	}
	s.writeBody(w, out)
}

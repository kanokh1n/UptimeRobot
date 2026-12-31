package handler

import (
	"html/template"
	"log/slog"
	"net/http"
)

var statusPage = template.Must(template.New("status").Parse(
	`<h1>Мои сайты</h1>
			{{range .}}
				{{if .Status}}
			  		<p style="color: green">{{.URL}}, {{.Status}}</p>
				{{else}}
					<p style="color: red">{{.URL}}, {{.Status}}</p>
				{{end}}
			{{end}}`))

func (h *MonitorHandler) Status(w http.ResponseWriter, r *http.Request) {
	monitors, err := h.srv.Accessibility(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	err = statusPage.Execute(w, monitors)
	if err != nil {
		slog.Error("render status error", slog.Any("error", err))
	}
}

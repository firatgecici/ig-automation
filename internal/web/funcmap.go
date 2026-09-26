package web

import (
	"html/template"
	"strings"
)

var funcMap = template.FuncMap{
	"join": strings.Join,
	"statusBadgeClass": func(status string) string {
		switch {
		case status == "sent":
			return "badge-success"
		case status == "failed":
			return "badge-error"
		case status == "pending":
			return "badge-warning"
		default:
			return "badge-muted"
		}
	},
}

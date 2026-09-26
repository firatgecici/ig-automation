package web

import (
	"fmt"
	"html/template"
	"strings"
	"time"
)

var funcMap = template.FuncMap{
	"join": strings.Join,
	"relativeTime": func(t time.Time) string {
		d := time.Since(t)
		switch {
		case d < time.Minute:
			return "az önce"
		case d < time.Hour:
			return fmt.Sprintf("%d dk önce", int(d.Minutes()))
		case d < 24*time.Hour:
			return fmt.Sprintf("%d sa önce", int(d.Hours()))
		case d < 7*24*time.Hour:
			return fmt.Sprintf("%d gün önce", int(d.Hours()/24))
		case d < 4*7*24*time.Hour:
			return fmt.Sprintf("%d hafta önce", int(d.Hours()/(24*7)))
		default:
			return fmt.Sprintf("%d ay önce", int(d.Hours()/(24*30)))
		}
	},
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

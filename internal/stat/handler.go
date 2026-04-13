package stat

import (
	"demo1/configs"
	"demo1/pkg/middleware"
	"demo1/pkg/res"
	"net/http"
	"time"
)

const (
	GroupByDay   = "day"
	GroupByMonth = "month"
)

type StatHandlerDeps struct {
	Config     *configs.Config
	Repository *StatRepository
}
type StatHandler struct {
	Config     *configs.Config
	Repository *StatRepository
}

func NewStatHandler(router *http.ServeMux, deps StatHandlerDeps) {
	handler := &StatHandler{
		deps.Config,
		deps.Repository,
	}
	router.Handle("GET /stat", middleware.IsAuth(handler.GetStatForPeriod(), deps.Config))

}
func (h *StatHandler) GetStatForPeriod() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		layout := "2006-02-01"

		fromStr := query.Get("from")
		toStr := query.Get("to")
		by := query.Get("by")
		if fromStr == "" || toStr == "" || by == "" {
			res.Json(w, "missing required parameters: from, to, by", http.StatusBadRequest)
			return
		}
		if by != GroupByDay && by != GroupByMonth {
			res.Json(w, "invalid by parameters", http.StatusBadRequest)
			return
		}

		from, err := time.Parse(layout, fromStr)
		if err != nil {
			res.Json(w, "Invalid from date format", http.StatusBadRequest)
			return
		}
		to, err := time.Parse(layout, toStr)
		if err != nil {
			res.Json(w, "Invalid to date format", http.StatusBadRequest)
			return
		}
		stats := h.Repository.GetStats(by, from, to)
		res.Json(w, stats, http.StatusOK)
	}

}

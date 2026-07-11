package profile

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/bmatei/libgo/awareauth"
	"github.com/bmatei/libgo/observability/logs"
	"github.com/julienschmidt/httprouter"
)

type profileResponse struct {
	Sub         string `json:"sub"`
	MemberSince string `json:"member_since"`
}

// Get godoc
// @Summary      Get profile
// @Description  Returns the app-owned Profile for the authenticated Identity,
// @Description  creating it if absent (create-if-absent read path). `member_since`
// @Description  is the app-owned first-login timestamp, which Aware does not carry.
// @Tags         profile
// @Produce      json
// @Success      200  {object}  profileResponse
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /profile [get]
func Get(svc ProfileService) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		ctx := r.Context()
		sub := awareauth.Sub(ctx)

		p, err := svc.Get(ctx, sub)
		if err != nil {
			logger := logs.FromContext(ctx)
			logger.Error().Err(err).Msg("Failed to load profile")
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load profile"})
			return
		}

		writeJSON(w, http.StatusOK, profileResponse{Sub: p.Sub, MemberSince: p.CreatedAt.Format(time.RFC3339)})
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

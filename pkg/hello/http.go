package hello

import (
	"encoding/json"
	"net/http"

	"github.com/bmatei/libgo/awareauth"
	"github.com/julienschmidt/httprouter"
)

type helloResponse struct {
	Message string `json:"message"`
}

// Hello godoc
// @Summary      Hello
// @Description  Returns a greeting message for the authenticated user
// @Tags         hello
// @Produce      json
// @Success      200  {object}  helloResponse
// @Failure      401  {object}  map[string]string
// @Router       /hello [get]
func Hello() httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		sub := awareauth.Sub(r.Context())
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(helloResponse{
			Message: "Hello, " + sub + "! This route is protected by your Aware session.",
		})
	}
}

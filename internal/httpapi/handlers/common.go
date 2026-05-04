package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"

	"Payment-Sandbox-App/internal/apperr"
	"Payment-Sandbox-App/internal/domain"
	"Payment-Sandbox-App/internal/httpapi/respond"
	"Payment-Sandbox-App/internal/repository"
)

// HandleHealth godoc
// @Summary Health check
// @Tags System
// @Produce json
// @Success 200 {object} respond.ErrorResponse
// @Router /healthz [get]
func (h *Handler) HandleHealth(w http.ResponseWriter, _ *http.Request) {
	respond.JSON(w, http.StatusOK, respond.Envelope{"success": true, "data": map[string]string{"status": "ok"}})
}

// HandleSwaggerSpec godoc
// @Summary Get swagger yaml
// @Tags System
// @Produce plain
// @Success 200 {string} string "swagger yaml"
// @Router /docs/swagger.yaml [get]
func (h *Handler) HandleSwaggerSpec(w http.ResponseWriter, _ *http.Request) {
	spec, err := os.ReadFile("docs/swagger.yaml")
	if err != nil {
		internalServerError(w)
		return
	}
	w.Header().Set("Content-Type", "application/yaml")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(spec)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid json body")
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := r.PathValue("id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

func pagination(r *http.Request) (int, int) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	return page, limit
}

func paginated(page, limit, total int, items any) respond.Envelope {
	return respond.Envelope{
		"success": true,
		"data":    items,
		"meta": domain.Pagination{
			Page:    page,
			Limit:   limit,
			Total:   total,
			HasNext: page*limit < total,
		},
	}
}

func internalServerError(w http.ResponseWriter) {
	respond.Error(w, http.StatusInternalServerError, "internal server error")
}

func respondFromServiceError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		respond.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if appErr, ok := apperr.As(err); ok {
		respond.ErrorWithCode(w, appErr.StatusCode(), toRespondErrorCode(appErr.ErrorCode()), appErr.Message())
		return
	}
	internalServerError(w)
}

func toRespondErrorCode(code apperr.Code) respond.ErrorCode {
	switch code {
	case apperr.CodeBadRequest:
		return respond.ErrCodeBadRequest
	case apperr.CodeUnauthorized:
		return respond.ErrCodeUnauthorized
	case apperr.CodeForbidden:
		return respond.ErrCodeForbidden
	case apperr.CodeNotFound:
		return respond.ErrCodeNotFound
	case apperr.CodeConflict:
		return respond.ErrCodeConflict
	case apperr.CodeTooManyRequests:
		return respond.ErrCodeTooManyRequests
	default:
		return respond.ErrCodeInternal
	}
}

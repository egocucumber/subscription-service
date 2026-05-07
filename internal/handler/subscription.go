package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/egocucumber/subscription-service/internal/domain"
)

const (
	defaultPage    = 1
	defaultPerPage = 20
	maxPerPage     = 100
)

// @Summary     Create subscription
// @Description Create a new subscription record for a user.
// @Tags        subscriptions
// @Accept      json
// @Produce     json
// @Param       body body     domain.CreateSubscriptionRequest true "Subscription payload"
// @Success     201  {object} domain.Subscription
// @Failure     400  {object} ErrorResponse
// @Failure     500  {object} ErrorResponse
// @Router      /api/v1/subscriptions [post]
func (h *Handler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateSubscriptionRequest
	if err := h.decodeAndValidate(r, &req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error:   "validation failed",
				Details: validationDetails(err),
			})
			return
		}
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	sub, err := h.svc.Create(r.Context(), req)
	if err != nil {
		slog.Error("create subscription", "error", err)
		if errors.Is(err, domain.ErrEndBeforeStart) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, sub)
}

// @Summary     Get subscription
// @Description Get a subscription by its UUID.
// @Tags        subscriptions
// @Produce     json
// @Param       id  path     string true "Subscription UUID"
// @Success     200 {object} domain.Subscription
// @Failure     400 {object} ErrorResponse
// @Failure     404 {object} ErrorResponse
// @Failure     500 {object} ErrorResponse
// @Router      /api/v1/subscriptions/{id} [get]
func (h *Handler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "id: "+err.Error())
		return
	}

	sub, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "subscription not found")
			return
		}
		slog.Error("get subscription", "id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, sub)
}

// @Summary     List subscriptions
// @Description Return a paginated list of subscriptions with optional filters.
// @Tags        subscriptions
// @Produce     json
// @Param       user_id      query    string false "Filter by user UUID"
// @Param       service_name query    string false "Filter by service name (partial match)"
// @Param       page         query    int    false "Page number (default 1)"
// @Param       per_page     query    int    false "Items per page (default 20, max 100)"
// @Success     200 {object} domain.ListResponse
// @Failure     400 {object} ErrorResponse
// @Failure     500 {object} ErrorResponse
// @Router      /api/v1/subscriptions [get]
func (h *Handler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filter := domain.ListFilter{
		Page:    parseIntQuery(q.Get("page"), defaultPage),
		PerPage: parseIntQuery(q.Get("per_page"), defaultPerPage),
	}
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > maxPerPage {
		filter.PerPage = defaultPerPage
	}

	if raw := q.Get("user_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "user_id: invalid UUID")
			return
		}
		filter.UserID = &id
	}
	if sn := q.Get("service_name"); sn != "" {
		filter.ServiceName = &sn
	}

	resp, err := h.svc.List(r.Context(), filter)
	if err != nil {
		slog.Error("list subscriptions", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// @Summary     Update subscription
// @Description Update an existing subscription. Only provided fields are changed.
// @Tags        subscriptions
// @Accept      json
// @Produce     json
// @Param       id   path     string                           true "Subscription UUID"
// @Param       body body     domain.UpdateSubscriptionRequest true "Fields to update"
// @Success     200  {object} domain.Subscription
// @Failure     400  {object} ErrorResponse
// @Failure     404  {object} ErrorResponse
// @Failure     500  {object} ErrorResponse
// @Router      /api/v1/subscriptions/{id} [put]
func (h *Handler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "id: "+err.Error())
		return
	}

	var req domain.UpdateSubscriptionRequest
	if err := h.decodeAndValidate(r, &req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error:   "validation failed",
				Details: validationDetails(err),
			})
			return
		}
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	sub, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "subscription not found")
			return
		}
		if errors.Is(err, domain.ErrEndBeforeStart) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("update subscription", "id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, sub)
}

// @Summary     Delete subscription
// @Description Permanently delete a subscription record.
// @Tags        subscriptions
// @Produce     json
// @Param       id  path string true "Subscription UUID"
// @Success     204 "No Content"
// @Failure     400 {object} ErrorResponse
// @Failure     404 {object} ErrorResponse
// @Failure     500 {object} ErrorResponse
// @Router      /api/v1/subscriptions/{id} [delete]
func (h *Handler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "id: "+err.Error())
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "subscription not found")
			return
		}
		slog.Error("delete subscription", "id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// @Summary     Total subscription cost
// @Description Calculate the total cost of subscriptions over a time period.
// @Description Optionally filter by user_id and/or service_name.
// @Description Cost = price * months_overlap for each matching subscription.
// @Tags        subscriptions
// @Produce     json
// @Param       from         query    string false "Period start (MM-YYYY, required)"
// @Param       to           query    string false "Period end   (MM-YYYY, required)"
// @Param       user_id      query    string false "Filter by user UUID"
// @Param       service_name query    string false "Filter by exact service name"
// @Success     200 {object} domain.TotalCostResponse
// @Failure     400 {object} ErrorResponse
// @Failure     500 {object} ErrorResponse
// @Router      /api/v1/subscriptions/total [get]
func (h *Handler) TotalCost(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	fromStr := q.Get("from")
	toStr := q.Get("to")
	if fromStr == "" || toStr == "" {
		writeError(w, http.StatusBadRequest, "query params 'from' and 'to' are required (MM-YYYY)")
		return
	}

	from, err := domain.ParseMonthYear(fromStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "'from': "+err.Error())
		return
	}
	to, err := domain.ParseMonthYear(toStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "'to': "+err.Error())
		return
	}

	filter := domain.TotalCostFilter{From: from, To: to}

	if raw := q.Get("user_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "user_id: invalid UUID")
			return
		}
		filter.UserID = &id
	}
	if sn := q.Get("service_name"); sn != "" {
		filter.ServiceName = &sn
	}

	resp, err := h.svc.TotalCost(r.Context(), filter)
	if err != nil {
		if err.Error() == "to must not be before from" {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("total cost", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func parseUUIDParam(r *http.Request, param string) (uuid.UUID, error) {
	raw := chi.URLParam(r, param)
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.UUID{}, errors.New("invalid UUID format")
	}
	return id, nil
}

func parseIntQuery(s string, def int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

package group

import (
	"chat_backend/internal/handlers"
	"chat_backend/pkg/logging"
	"context"
	"encoding/json"
	"github.com/julienschmidt/httprouter"
	"net/http"
)

type Handler struct {
	service *Service
	logger  *logging.Logger
}

func NewHandler(service *Service, logger *logging.Logger) handlers.Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) Register(router *httprouter.Router) {
	h.logger.Info("Registering group handlers")
	router.GET("/groups", h.FindAll)
	router.GET("/groups/messages", h.GetMessages)
	router.POST("/groups", h.CreateGroup)
	router.POST("/groups/add-user", h.AddUserToGroup)
	router.POST("/groups/remove-user", h.RemoveUserFromGroup)
	router.POST("/groups/promote-admin", h.PromoteUserToAdmin)
	router.POST("/groups/demote-admin", h.DemoteAdminToUser)
	router.POST("/groups/ban-user", h.BanUserFromGroup)
	router.POST("/groups/unban-user", h.UnbanUserFromGroup)

}

func (h *Handler) FindAll(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id parameter is required", http.StatusBadRequest)
		return
	}

	groups, err := h.service.FindAll(r.Context(), userID)
	if err != nil {
		h.logger.Error(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

func (h *Handler) CreateGroup(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var dto CreateGroupDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		h.logger.Errorf("Failed to decode create group DTO: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	group, err := h.service.CreateGroup(context.Background(), dto)
	if err != nil {
		h.logger.Errorf("Failed to create group: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(group)
}

func (h *Handler) AddUserToGroup(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var dto AddUserToGroupDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		h.logger.Errorf("Failed to decode add user to group DTO: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.AddUserToGroup(context.Background(), dto); err != nil {
		h.logger.Errorf("Failed to add user to group: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) RemoveUserFromGroup(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var dto RemoveUserFromGroupDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		h.logger.Errorf("Failed to decode remove user from group DTO: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.RemoveUserFromGroup(context.Background(), dto); err != nil {
		h.logger.Errorf("Failed to remove user from group: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) GetMessages(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	groupID := r.URL.Query().Get("group_id")
	if groupID == "" {
		http.Error(w, "group_id parameter is required", http.StatusBadRequest)
		return
	}

	messages, err := h.service.GetMessages(r.Context(), groupID)
	if err != nil {
		h.logger.Error(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

func (h *Handler) PromoteUserToAdmin(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var dto PromoteUserToAdminDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		h.logger.Errorf("Failed to decode promote user to admin DTO: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.PromoteUserToAdmin(context.Background(), dto); err != nil {
		h.logger.Errorf("Failed to promote user to admin: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) DemoteAdminToUser(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var dto DemoteAdminToUserDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		h.logger.Errorf("Failed to decode demote admin to user DTO: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.DemoteAdminToUser(context.Background(), dto); err != nil {
		h.logger.Errorf("Failed to demote admin to user: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) BanUserFromGroup(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var dto BanUserFromGroupDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		h.logger.Errorf("Failed to decode ban user from group DTO: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.BanUserFromGroup(context.Background(), dto); err != nil {
		h.logger.Errorf("Failed to ban user from group: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) UnbanUserFromGroup(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var dto UnbanUserFromGroupDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		h.logger.Errorf("Failed to decode unban user from group DTO: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.UnbanUserFromGroup(context.Background(), dto); err != nil {
		h.logger.Errorf("Failed to unban user from group: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

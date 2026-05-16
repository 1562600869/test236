package handler

import (
	"encoding/json"
	"github-contribution-tracker/internal/model"
	"github-contribution-tracker/internal/service"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Handler struct {
	service *service.Service
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	path := r.URL.Path

	switch {
	case strings.HasPrefix(path, "/static/"):
		h.serveStatic(w, r)
	case path == "/" || path == "":
		h.serveIndex(w, r)
	case path == "/api/projects" && r.Method == "GET":
		h.getProjects(w, r)
	case path == "/api/projects" && r.Method == "POST":
		h.createProject(w, r)
	case strings.HasPrefix(path, "/api/projects/") && strings.HasSuffix(path, "/sync") && r.Method == "POST":
		h.syncProject(w, r)
	case strings.HasPrefix(path, "/api/projects/") && r.Method == "GET":
		h.getProject(w, r)
	case strings.HasPrefix(path, "/api/tasks/") && r.Method == "GET":
		h.getTask(w, r)
	case path == "/api/contributors" && r.Method == "GET":
		h.getContributors(w, r)
	case strings.HasPrefix(path, "/api/contributors/") && r.Method == "GET":
		h.getContributor(w, r)
	case path == "/api/leaderboard" && r.Method == "GET":
		h.getLeaderboard(w, r)
	case path == "/api/achievements" && r.Method == "GET":
		h.getAchievements(w, r)
	case path == "/api/dependencies" && r.Method == "GET":
		h.getDependencies(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) serveStatic(w http.ResponseWriter, r *http.Request) {
	fs := http.FileServer(http.Dir("."))
	fs.ServeHTTP(w, r)
}

func (h *Handler) serveIndex(w http.ResponseWriter, r *http.Request) {
	content, err := os.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(content)
}

func (h *Handler) respondJSON(w http.ResponseWriter, code int, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(model.APIResponse{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

func (h *Handler) getProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.service.GetAllProjects()
	if err != nil {
		h.respondJSON(w, http.StatusInternalServerError, nil, err.Error())
		return
	}
	h.respondJSON(w, http.StatusOK, projects, "success")
}

func (h *Handler) createProject(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		GitHubURL   string `json:"github_url"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondJSON(w, http.StatusBadRequest, nil, "invalid request body")
		return
	}

	if req.Name == "" || req.GitHubURL == "" {
		h.respondJSON(w, http.StatusBadRequest, nil, "name and github_url are required")
		return
	}

	project, err := h.service.RegisterProject(req.Name, req.GitHubURL, req.Description)
	if err != nil {
		h.respondJSON(w, http.StatusInternalServerError, nil, err.Error())
		return
	}

	h.respondJSON(w, http.StatusCreated, project, "project created")
}

func (h *Handler) getProject(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/projects/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.respondJSON(w, http.StatusBadRequest, nil, "invalid project id")
		return
	}

	project, err := h.service.GetProjectByID(id)
	if err != nil {
		h.respondJSON(w, http.StatusNotFound, nil, "project not found")
		return
	}

	h.respondJSON(w, http.StatusOK, project, "success")
}

func (h *Handler) syncProject(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/projects/")
	idStr := strings.TrimSuffix(path, "/sync")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.respondJSON(w, http.StatusBadRequest, nil, "invalid project id")
		return
	}

	taskID := h.service.StartSyncTask(id)

	h.respondJSON(w, http.StatusOK, map[string]string{"task_id": taskID}, "sync task started")
}

func (h *Handler) getTask(w http.ResponseWriter, r *http.Request) {
	taskID := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	if taskID == "" {
		h.respondJSON(w, http.StatusBadRequest, nil, "task id is required")
		return
	}

	task, ok := h.service.GetTaskManager().GetTask(taskID)
	if !ok {
		h.respondJSON(w, http.StatusNotFound, nil, "task not found")
		return
	}

	h.respondJSON(w, http.StatusOK, task, "success")
}

func (h *Handler) getContributors(w http.ResponseWriter, r *http.Request) {
	contributors, err := h.service.GetAllContributors()
	if err != nil {
		h.respondJSON(w, http.StatusInternalServerError, nil, err.Error())
		return
	}
	h.respondJSON(w, http.StatusOK, contributors, "success")
}

func (h *Handler) getContributor(w http.ResponseWriter, r *http.Request) {
	login := strings.TrimPrefix(r.URL.Path, "/api/contributors/")
	if login == "" {
		h.respondJSON(w, http.StatusBadRequest, nil, "login is required")
		return
	}

	contributor, err := h.service.GetContributorByLogin(login)
	if err != nil {
		h.respondJSON(w, http.StatusNotFound, nil, "contributor not found")
		return
	}

	h.respondJSON(w, http.StatusOK, contributor, "success")
}

func (h *Handler) getLeaderboard(w http.ResponseWriter, r *http.Request) {
	timeRange := r.URL.Query().Get("range")
	if timeRange == "" {
		timeRange = "all"
	}

	contributors, err := h.service.GetLeaderboard(timeRange)
	if err != nil {
		h.respondJSON(w, http.StatusInternalServerError, nil, err.Error())
		return
	}
	h.respondJSON(w, http.StatusOK, contributors, "success")
}

func (h *Handler) getAchievements(w http.ResponseWriter, r *http.Request) {
	achievements, err := h.service.GetAllAchievements()
	if err != nil {
		h.respondJSON(w, http.StatusInternalServerError, nil, err.Error())
		return
	}
	h.respondJSON(w, http.StatusOK, achievements, "success")
}

func (h *Handler) getDependencies(w http.ResponseWriter, r *http.Request) {
	dependencies, err := h.service.GetAllDependencies()
	if err != nil {
		h.respondJSON(w, http.StatusInternalServerError, nil, err.Error())
		return
	}
	h.respondJSON(w, http.StatusOK, dependencies, "success")
}

func GetStaticPath() string {
	dir, _ := os.Getwd()
	return filepath.Join(dir, "static")
}

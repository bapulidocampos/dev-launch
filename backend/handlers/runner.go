package handlers

import (
	"net/http"
	"os/exec"
	"strings"

	"dev-launch/core"
	"github.com/gin-gonic/gin"
)

type RunnerHandler struct {
	store  *core.Store
	runner *core.Runner
}

func NewRunnerHandler(store *core.Store, runner *core.Runner) *RunnerHandler {
	return &RunnerHandler{store: store, runner: runner}
}

func (h *RunnerHandler) Start(c *gin.Context) {
	projectName := c.Param("name")
	serviceName := c.Param("service")

	project, ok := h.store.GetByName(projectName)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	var svc *struct {
		Command string
		WorkDir string
	}
	for _, s := range project.Services {
		if s.Name == serviceName {
			workDir := s.Path
			if workDir == "" {
				workDir = project.BasePath
			}
			svc = &struct {
				Command string
				WorkDir string
			}{s.Command, workDir}
			break
		}
	}
	if svc == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "service not found"})
		return
	}

	if err := h.runner.Start(projectName, serviceName, svc.Command, svc.WorkDir); err != nil {
		status := http.StatusInternalServerError
		if strings.Contains(err.Error(), "already running") {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "running"})
}

func (h *RunnerHandler) Stop(c *gin.Context) {
	projectName := c.Param("name")
	serviceName := c.Param("service")

	if err := h.runner.Stop(projectName, serviceName); err != nil {
		status := http.StatusInternalServerError
		if strings.Contains(err.Error(), "not running") {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "stopped"})
}

func (h *RunnerHandler) Status(c *gin.Context) {
	projectName := c.Param("name")
	serviceName := c.Param("service")

	status := h.runner.GetStatus(projectName, serviceName)
	c.JSON(http.StatusOK, gin.H{"status": status})
}

func (h *RunnerHandler) OpenInCursor(c *gin.Context) {
	projectName := c.Param("name")
	serviceName := c.Param("service")

	project, ok := h.store.GetByName(projectName)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	path := project.BasePath
	for _, s := range project.Services {
		if s.Name == serviceName {
			if s.Path != "" {
				path = s.Path
			}
			break
		}
	}

	if err := exec.Command("cursor", path).Start(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cursor not found in PATH"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"opened": path})
}

func (h *RunnerHandler) Logs(c *gin.Context) {
	projectName := c.Param("name")
	serviceName := c.Param("service")

	logs := h.runner.GetLogs(projectName, serviceName)
	if logs == nil {
		logs = []string{}
	}
	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

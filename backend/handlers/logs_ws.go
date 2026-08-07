package handlers

import (
	"net/http"

	"dev-launch/core"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type LogsHandler struct {
	runner *core.Runner
}

func NewLogsHandler(runner *core.Runner) *LogsHandler {
	return &LogsHandler{runner: runner}
}

func (h *LogsHandler) Stream(c *gin.Context) {
	projectName := c.Param("name")
	serviceName := c.Param("service")

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	rp := h.runner.GetProcess(projectName, serviceName)
	if rp == nil {
		conn.WriteMessage(websocket.TextMessage, []byte("[service not running]"))
		return
	}

	for _, line := range rp.Logs() {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(line)); err != nil {
			return
		}
	}

	ch := rp.Subscribe()
	defer rp.Unsubscribe(ch)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	for {
		select {
		case <-done:
			return
		case line, ok := <-ch:
			if !ok {
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, []byte(line)); err != nil {
				return
			}
		}
	}
}

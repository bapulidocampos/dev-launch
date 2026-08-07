package models

type Service struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Command string `json:"command"`
	Enabled bool   `json:"enabled"`
}

type Project struct {
	Name     string    `json:"name"`
	BasePath string    `json:"basePath"`
	Services []Service `json:"services"`
}

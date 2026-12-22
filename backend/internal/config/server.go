package config

type Server struct {
	Port           string   `json:"port"`
	Env            string   `json:"env"`
	AccessSecret   string   `json:"-"`
	RefreshSecret  string   `json:"-"`
	AllowedOrigins []string `json:"allowed_origins"`
}

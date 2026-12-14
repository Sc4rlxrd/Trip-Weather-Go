package healthcheck

import (
	"net/http"
	"os"
	"time"
)

// Run consulta /api/health no próprio container e devolve o código de saída
// (0 = saudável).
func Run(portEnv, defaultPort string) int {
	port := os.Getenv(portEnv)
	if port == "" {
		port = defaultPort
	}

	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/api/health")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

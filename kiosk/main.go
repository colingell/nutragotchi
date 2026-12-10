package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	portFlag := flag.Int("port", 8080, "local kiosk server port")
	hostFlag := flag.String("host", "", "optional host override (defaults to 127.0.0.1 locally, or all interfaces when PORT is set)")
	flag.Parse()

	host := "127.0.0.1"
	port := *portFlag
	boundToEnvPort := false

	if envPort := strings.TrimSpace(os.Getenv("PORT")); envPort != "" {
		parsed, err := strconv.Atoi(envPort)
		if err != nil {
			log.Fatalf("invalid PORT environment variable %q: %v", envPort, err)
		}
		port = parsed
		host = ""
		boundToEnvPort = true
	}

	if *hostFlag != "" {
		host = *hostFlag
	} else if !boundToEnvPort && strings.TrimSpace(os.Getenv("NUTRAGOTCHI_HOST")) != "" {
		host = strings.TrimSpace(os.Getenv("NUTRAGOTCHI_HOST"))
	}

	if port < 1 || port > 65535 {
		log.Fatal("port must be between 1 and 65535")
	}

	address := net.JoinHostPort(host, strconv.Itoa(port))
	server := &http.Server{
		Addr:              address,
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	if host == "" {
		log.Printf("Nutragotchi listening on all interfaces port %d (%s)", port, address)
	} else {
		log.Printf("Nutragotchi available at http://%s", address)
	}
	log.Fatal(server.ListenAndServe())
}

package main

import (
	"fmt"
	"net"
	"os/exec"
	"strings"
)

func readConfig() (Config, error) {
	out, err := exec.Command("gsettings", "list-recursively", "org.gnome.system.proxy").Output()
	if err != nil {
		return Config{}, fmt.Errorf("run gsettings: %w", err)
	}
	return parseGSettings(string(out)), nil
}

// parseGSettings parses "<schema> <key> <GVariant value>" lines.
func parseGSettings(out string) Config {
	settings := map[string]string{}
	for line := range strings.Lines(out) {
		schema, rest, _ := strings.Cut(strings.TrimSpace(line), " ")
		key, value, _ := strings.Cut(rest, " ")
		settings[strings.TrimPrefix(schema, "org.gnome.system.proxy")+"."+key] = strings.Trim(value, `'"`)
	}
	if settings[".mode"] != "manual" {
		return Config{}
	}

	proxy := func(scheme string) string {
		host, port := settings["."+scheme+".host"], settings["."+scheme+".port"]
		if host == "" || port == "0" {
			return ""
		}
		return net.JoinHostPort(host, port)
	}
	cfg := Config{
		HTTP:  proxy("http"),
		HTTPS: proxy("https"),
		FTP:   proxy("ftp"),
		SOCKS: proxy("socks"),
	}
	// An empty list is printed as "@as []".
	hosts := strings.Trim(strings.TrimPrefix(settings[".ignore-hosts"], "@as "), "[]")
	for host := range strings.SplitSeq(hosts, ", ") {
		if host = strings.Trim(host, `'"`); host != "" {
			cfg.NoProxy = append(cfg.NoProxy, host)
		}
	}
	return cfg
}

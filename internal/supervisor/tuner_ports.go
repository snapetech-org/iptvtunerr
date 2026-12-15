package supervisor

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

// TunerPorts assigns stable HTTP endpoints to the supervisor's run and serve children.
type TunerPorts struct {
	StateFile     string `json:"stateFile"`
	FirstPort     int    `json:"firstPort"`
	LastPort      int    `json:"lastPort"`
	BindHost      string `json:"bindHost"`
	AdvertiseHost string `json:"advertiseHost"`
}

var tunerIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
var tunerHostPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]*$`)

func (cfg *Config) assignTunerPorts(ctx context.Context, configPath string) error {
	pool := *cfg.TunerPorts
	if pool.FirstPort < 1 || pool.LastPort > 65535 || pool.FirstPort > pool.LastPort {
		return errors.New("expected 1 <= firstPort <= lastPort <= 65535")
	}
	if pool.BindHost == "" {
		pool.BindHost = "127.0.0.1"
	}
	if !validTunerHost(pool.BindHost) || !validTunerHost(pool.AdvertiseHost) {
		return errors.New("bindHost and advertiseHost must be hostnames or unbracketed IP addresses")
	}
	if ip := net.ParseIP(pool.AdvertiseHost); ip != nil && ip.IsUnspecified() {
		return errors.New("advertiseHost must be reachable from the media server")
	}
	statePath := strings.TrimSpace(pool.StateFile)
	if statePath == "" {
		return errors.New("stateFile is required")
	}
	if !filepath.IsAbs(statePath) {
		statePath = filepath.Join(filepath.Dir(configPath), statePath)
	}
	statePath, err := filepath.Abs(statePath)
	if err != nil {
		return err
	}

	ids := make([]string, len(cfg.Instances))
	seen := make(map[string]bool)
	for i, inst := range cfg.Instances {
		id := inst.Env["IPTV_TUNERR_DEVICE_ID"]
		if id == "" {
			id = inst.Name
		}
		if !tunerIDPattern.MatchString(id) {
			return fmt.Errorf("%q: device ID must contain only letters, digits, underscores and hyphens and start with a letter or digit", inst.Name)
		}
		key := strings.ToLower(id)
		if seen[key] {
			return fmt.Errorf("duplicate tuner device ID %q", id)
		}
		seen[key] = true
		ids[i] = id
		if inst.Disabled {
			continue
		}
		if inst.Args[0] != "run" && inst.Args[0] != "serve" {
			return fmt.Errorf("%q: tunerPorts requires a run or serve child", inst.Name)
		}
		for _, arg := range inst.Args[1:] {
			flag, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
			if strings.HasPrefix(arg, "-") && (flag == "addr" || flag == "base-url" || flag == "device-id") {
				return fmt.Errorf("%q: tunerPorts manages -%s", inst.Name, flag)
			}
		}
	}

	ports, err := pool.allocate(ctx, statePath, cfg.Instances, ids)
	if err != nil {
		return err
	}
	for i := range cfg.Instances {
		inst := &cfg.Instances[i]
		if inst.Disabled {
			continue
		}
		port := strconv.Itoa(ports[i])
		baseURL := "http://" + net.JoinHostPort(pool.AdvertiseHost, port)
		addr := net.JoinHostPort(pool.BindHost, port)
		args := []string{inst.Args[0], "-addr=" + addr, "-base-url=" + baseURL}
		inst.Args = append(args, inst.Args[1:]...)
		if inst.Env == nil {
			inst.Env = make(map[string]string)
		}
		inst.Env["IPTV_TUNERR_DEVICE_ID"] = ids[i]
		inst.Env["IPTV_TUNERR_BASE_URL"] = baseURL
		if inst.Env["IPTV_TUNERR_FRIENDLY_NAME"] == "" {
			inst.Env["IPTV_TUNERR_FRIENDLY_NAME"] = inst.Name
		}
		// These listeners otherwise compete for the same default ports.
		if _, ok := inst.Env["IPTV_TUNERR_WEBUI_DISABLED"]; !ok {
			inst.Env["IPTV_TUNERR_WEBUI_DISABLED"] = "1"
		}
		if _, ok := inst.Env["IPTV_TUNERR_HDHR_NETWORK_MODE"]; !ok {
			inst.Env["IPTV_TUNERR_HDHR_NETWORK_MODE"] = "0"
		}
		log.Printf("supervisor[%s]: tuner %s at %s (bind %s)", inst.Name, ids[i], baseURL, addr)
	}
	return nil
}

func validTunerHost(host string) bool {
	return net.ParseIP(host) != nil || tunerHostPattern.MatchString(host)
}

func (pool TunerPorts) allocate(ctx context.Context, statePath string, instances []Instance, ids []string) ([]int, error) {
	path := filepath.ToSlash(statePath)
	// A file URI escapes query characters in the path and preserves Windows drive letters.
	if filepath.VolumeName(statePath) != "" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: "_pragma=busy_timeout(5000)&_txlock=immediate"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	defer db.Close()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS tuner_ports (
		device_id TEXT PRIMARY KEY COLLATE NOCASE,
		port INTEGER NOT NULL UNIQUE CHECK (port BETWEEN 1 AND 65535)
	)`); err != nil {
		return nil, err
	}

	rows, err := tx.QueryContext(ctx, "SELECT device_id, port FROM tuner_ports")
	if err != nil {
		return nil, err
	}
	reserved := make(map[int]bool)
	saved := make(map[string]int)
	canonicalIDs := make(map[string]string)
	for rows.Next() {
		var id string
		var port int
		if err := rows.Scan(&id, &port); err != nil {
			rows.Close()
			return nil, err
		}
		if port < pool.FirstPort || port > pool.LastPort {
			rows.Close()
			return nil, fmt.Errorf("saved port %d for tuner %q is outside the configured range", port, id)
		}
		saved[id] = port
		canonicalIDs[strings.ToLower(id)] = id
		reserved[port] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	ports := make([]int, len(ids))
	next := pool.FirstPort
	for i, id := range ids {
		if instances[i].Disabled {
			continue
		}
		if canonical := canonicalIDs[strings.ToLower(id)]; canonical != "" && canonical != id {
			return nil, fmt.Errorf("device ID %q was reserved with spelling %q", id, canonical)
		}
		if port := saved[id]; port != 0 {
			ports[i] = port
			continue
		}
		for next <= pool.LastPort && reserved[next] {
			next++
		}
		if next > pool.LastPort {
			return nil, fmt.Errorf("tuner port range %d-%d exhausted while assigning %q", pool.FirstPort, pool.LastPort, id)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO tuner_ports (device_id, port) VALUES (?, ?)", id, next); err != nil {
			return nil, fmt.Errorf("save assignment for %q: %w", id, err)
		}
		ports[i] = next
		next++
	}
	return ports, tx.Commit()
}

package supervisor

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTunerPortsPersistAcrossReorderAndRemoval(t *testing.T) {
	path := filepath.Join(t.TempDir(), "supervisor.json")
	pool := TunerPorts{
		StateFile: "ports #1.sqlite", FirstPort: 5200, LastPort: 5202,
		AdvertiseHost: "::1",
	}
	configure := func(instances ...Instance) Config {
		t.Helper()
		cfg := Config{TunerPorts: &pool, Instances: instances}
		if err := cfg.assignTunerPorts(context.Background(), path); err != nil {
			t.Fatal(err)
		}
		return cfg
	}

	sports := Instance{Name: "sports", Args: []string{"run", "-skip-index"}}
	news := Instance{Name: "news", Args: []string{"serve"}}
	cfg := configure(sports, news)
	wantArgs := []string{"run", "-addr=127.0.0.1:5200", "-base-url=http://[::1]:5200", "-skip-index"}
	if got := cfg.Instances[0].Args; !reflect.DeepEqual(got, wantArgs) {
		t.Fatalf("args = %q, want %q", got, wantArgs)
	}
	env := cfg.Instances[0].Env
	if env["IPTV_TUNERR_DEVICE_ID"] != "sports" || env["IPTV_TUNERR_FRIENDLY_NAME"] != "sports" ||
		env["IPTV_TUNERR_WEBUI_DISABLED"] != "1" || env["IPTV_TUNERR_HDHR_NETWORK_MODE"] != "0" {
		t.Fatalf("unexpected child env: %v", env)
	}
	cfg = configure(news, Instance{Name: "weather", Args: []string{"serve"}})
	if got := cfg.Instances[0].Env["IPTV_TUNERR_BASE_URL"]; got != "http://[::1]:5201" {
		t.Fatalf("news changed endpoint: %q", got)
	}
	if got := cfg.Instances[1].Env["IPTV_TUNERR_BASE_URL"]; got != "http://[::1]:5202" {
		t.Fatalf("weather reused a reserved port: %q", got)
	}
	cfg = configure(news, sports)
	if got := cfg.Instances[1].Args; !reflect.DeepEqual(got, wantArgs) {
		t.Fatalf("returning sports changed endpoint: %q", got)
	}
}

func TestTunerPortAllocationRollsBackWhenExhausted(t *testing.T) {
	ctx := context.Background()
	pool := TunerPorts{FirstPort: 5200, LastPort: 5201}
	state := filepath.Join(t.TempDir(), "ports.sqlite")
	instances := []Instance{{}, {}}
	_, err := pool.allocate(ctx, state, instances, []string{"old", "disabled"})
	if err != nil {
		t.Fatal(err)
	}
	pool.LastPort++
	_, err = pool.allocate(ctx, state, instances, []string{"first", "second"})
	if err == nil || !strings.Contains(err.Error(), "exhausted") {
		t.Fatalf("expected exhaustion, got %v", err)
	}
	ports, err := pool.allocate(ctx, state, instances[:1], []string{"replacement"})
	if err != nil || !reflect.DeepEqual(ports, []int{5202}) {
		t.Fatalf("last port was not available after rollback: ports=%v err=%v", ports, err)
	}
}

func TestTunerPortAllocationSerializesConcurrentUpdates(t *testing.T) {
	pool := TunerPorts{FirstPort: 5200, LastPort: 5201}
	state := filepath.Join(t.TempDir(), "ports.sqlite")
	type result struct {
		ports []int
		err   error
	}
	results := make(chan result, 2)
	for _, id := range []string{"news", "sports"} {
		go func() {
			ports, err := pool.allocate(context.Background(), state, []Instance{{}}, []string{id})
			results <- result{ports, err}
		}()
	}
	a, b := <-results, <-results
	if a.err != nil || b.err != nil || a.ports[0] == b.ports[0] {
		t.Fatalf("concurrent allocations: %+v, %+v", a, b)
	}
}

func TestTunerPortsRejectConflictingChildSettings(t *testing.T) {
	pool := TunerPorts{StateFile: "ports.sqlite", FirstPort: 5200, LastPort: 5201, AdvertiseHost: "localhost"}
	for _, arg := range []string{"--addr=:9999", "-base-url", "-device-id=other"} {
		cfg := Config{TunerPorts: &pool, Instances: []Instance{{Name: "news", Args: []string{"serve", arg}}}}
		err := cfg.assignTunerPorts(context.Background(), filepath.Join(t.TempDir(), "supervisor.json"))
		if err == nil || !strings.Contains(err.Error(), "manages") {
			t.Fatalf("args with %s: got %v", arg, err)
		}
	}
	cfg := Config{TunerPorts: &pool, Instances: []Instance{
		{Name: "news", Args: []string{"serve"}},
		{Name: "other", Args: []string{"serve"}, Env: map[string]string{"IPTV_TUNERR_DEVICE_ID": "NEWS"}},
	}}
	err := cfg.assignTunerPorts(context.Background(), filepath.Join(t.TempDir(), "supervisor.json"))
	if err == nil || !strings.Contains(err.Error(), "duplicate tuner device ID") {
		t.Fatalf("duplicate identity: got %v", err)
	}
}

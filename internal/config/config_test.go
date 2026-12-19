package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateRejectsUnsupportedPersistentQueueOverride(t *testing.T) {
	cfg := Default()
	cfg.DefaultStoreType = StoreSQLite
	cfg.QueueStoreType = StorePostgres

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !strings.Contains(err.Error(), "QueueStoreType") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateAllowsMemoryQueueOverride(t *testing.T) {
	cfg := Default()
	cfg.DefaultStoreType = StoreSQLite
	cfg.QueueStoreType = StoreMemory

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestValidateHostMonitoring(t *testing.T) {
	t.Run("valid settings", func(t *testing.T) {
		cfg := Default()
		cfg.HostMonitoring.Enabled = true
		cfg.HostMonitoring.IntervalSeconds = 10
		cfg.HostMonitoring.QoS = 1
		cfg.HostMonitoring.BaseTopic = "nodes/test/host"
		if err := cfg.Validate(); err != nil {
			t.Fatalf("expected valid config, got error: %v", err)
		}
	})

	t.Run("invalid interval", func(t *testing.T) {
		cfg := Default()
		cfg.HostMonitoring.Enabled = true
		cfg.HostMonitoring.IntervalSeconds = 0
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for interval <= 0")
		}
	})

	t.Run("invalid QoS", func(t *testing.T) {
		cfg := Default()
		cfg.HostMonitoring.Enabled = true
		cfg.HostMonitoring.QoS = 3
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for QoS > 2")
		}
	})

	t.Run("empty BaseTopic", func(t *testing.T) {
		cfg := Default()
		cfg.HostMonitoring.Enabled = true
		cfg.HostMonitoring.BaseTopic = ""
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected error for empty BaseTopic")
		}
	})
}

func TestGraphQLDefault(t *testing.T) {
	cfg := Default()
	if !cfg.GraphQL.HTTPEnabled() || cfg.GraphQL.Port != 4000 {
		t.Fatalf("expected HTTPEnabled on port 4000, got %d", cfg.GraphQL.Port)
	}
	if !cfg.GraphQL.TLSEnabled() || cfg.GraphQL.TLSPort != 4443 {
		t.Fatalf("expected TLSEnabled on port 4443, got %d", cfg.GraphQL.TLSPort)
	}
}

func TestGraphQLLoadYAML(t *testing.T) {
	t.Run("only Port defined enables HTTP and disables TLS", func(t *testing.T) {
		tmp := filepath.Join(t.TempDir(), "config.yaml")
		yaml := []byte("GraphQL:\n  Port: 4001\n")
		if err := os.WriteFile(tmp, yaml, 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(tmp)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if !cfg.GraphQL.HTTPEnabled() || cfg.GraphQL.Port != 4001 {
			t.Fatalf("expected HTTPEnabled on port 4001, got %v (%d)", cfg.GraphQL.HTTPEnabled(), cfg.GraphQL.Port)
		}
		if cfg.GraphQL.TLSEnabled() || cfg.GraphQL.TLSPort != 0 {
			t.Fatalf("expected TLSEnabled to be false when TLSPort is omitted, got %v (%d)", cfg.GraphQL.TLSEnabled(), cfg.GraphQL.TLSPort)
		}
	})

	t.Run("only TLSPort defined enables TLS and disables HTTP", func(t *testing.T) {
		tmp := filepath.Join(t.TempDir(), "config.yaml")
		yaml := []byte("GraphQL:\n  TLSPort: 4443\n")
		if err := os.WriteFile(tmp, yaml, 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(tmp)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if cfg.GraphQL.HTTPEnabled() || cfg.GraphQL.Port != 0 {
			t.Fatalf("expected HTTP to be disabled when Port is omitted, got %v (%d)", cfg.GraphQL.HTTPEnabled(), cfg.GraphQL.Port)
		}
		if !cfg.GraphQL.TLSEnabled() || cfg.GraphQL.TLSPort != 4443 {
			t.Fatalf("expected TLSEnabled on port 4443, got %v (%d)", cfg.GraphQL.TLSEnabled(), cfg.GraphQL.TLSPort)
		}
	})

	t.Run("both Port and TLSPort defined enables both", func(t *testing.T) {
		tmp := filepath.Join(t.TempDir(), "config.yaml")
		yaml := []byte("GraphQL:\n  Port: 4001\n  TLSPort: 4443\n")
		if err := os.WriteFile(tmp, yaml, 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(tmp)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if !cfg.GraphQL.HTTPEnabled() || cfg.GraphQL.Port != 4001 {
			t.Fatalf("expected HTTP enabled on 4001")
		}
		if !cfg.GraphQL.TLSEnabled() || cfg.GraphQL.TLSPort != 4443 {
			t.Fatalf("expected TLS enabled on 4443")
		}
	})

	t.Run("omitted GraphQL section keeps Default ports", func(t *testing.T) {
		tmp := filepath.Join(t.TempDir(), "config.yaml")
		yaml := []byte("Metrics:\n  Enabled: true\n")
		if err := os.WriteFile(tmp, yaml, 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(tmp)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if !cfg.GraphQL.HTTPEnabled() || cfg.GraphQL.Port != 4000 {
			t.Fatalf("expected HTTP port 4000, got %d", cfg.GraphQL.Port)
		}
		if !cfg.GraphQL.TLSEnabled() || cfg.GraphQL.TLSPort != 4443 {
			t.Fatalf("expected TLS port 4443, got %d", cfg.GraphQL.TLSPort)
		}
	})
}

func TestDebAndExampleConfigsValidate(t *testing.T) {
	files := []string{
		"../../config.yaml.example",
		"../../scripts/deb/config.yaml",
	}
	for _, rel := range files {
		path, err := filepath.Abs(rel)
		if err != nil {
			t.Fatalf("abs path %s: %v", rel, err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("Load %s: %v", rel, err)
		}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("Validate %s: %v", rel, err)
		}
	}
}

func TestWinCCOaStoresLegacyKeyRejected(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "config.yaml")
	yaml := []byte("WinCCOaNative:\n  Enabled: true\n  Stores: [DeviceConfig]\n")
	if err := os.WriteFile(tmp, yaml, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(tmp); err == nil || !strings.Contains(err.Error(), "ConfigStoreType: WINCCOA") {
		t.Fatalf("expected the removed Stores key to be rejected, got %v", err)
	}
	cfg := Default()
	cfg.ConfigStoreType = StoreWinCCOA
	cfg.SessionStoreType = StoreWinCCOA
	if err := cfg.Validate(); err != nil || !cfg.UsesWinCCOaStores() {
		t.Fatalf("WINCCOA store types: %v", err)
	}
	cfg.ConfigStoreType, cfg.SessionStoreType = StoreSQLite, StoreSQLite
	cfg.RetainedStoreType = StoreWinCCOA
	if err := cfg.Validate(); err != nil || !cfg.UsesWinCCOaStores() {
		t.Fatalf("RetainedStoreType WINCCOA: %v", err)
	}
	cfg.QueueStoreType = StoreWinCCOA
	if err := cfg.Validate(); err == nil {
		t.Fatal("QueueStoreType WINCCOA must be rejected")
	}
}

func TestDefaultStoreWinCCOA(t *testing.T) {
	cfg := Default()
	cfg.DefaultStoreType = StoreWinCCOA
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]StoreType{
		"config": cfg.ConfigStore(), "session": cfg.SessionStore(), "retained": cfg.RetainedStore(), "user": cfg.UserStore(),
	} {
		if got != StoreWinCCOA {
			t.Errorf("%s store %s, want WINCCOA", name, got)
		}
	}
	if cfg.QueueStore() != StoreMemory || cfg.MetricsStore() != StoreMemory {
		t.Errorf("queue %s metrics %s, want MEMORY", cfg.QueueStore(), cfg.MetricsStore())
	}
	cfg.SessionStoreType = StoreMemory
	if err := cfg.Validate(); err != nil {
		t.Errorf("SessionStoreType MEMORY: %v", err)
	}
	for _, bad := range []func(*Config){
		func(c *Config) { c.SessionStoreType = StoreSQLite },
		func(c *Config) { c.ConfigStoreType = StoreMemory },
		func(c *Config) { c.QueueStoreType = StoreSQLite },
		func(c *Config) { c.Metrics.StoreType = StoreSQLite },
		func(c *Config) { c.UserStoreType = StorePostgres },
	} {
		c := Default()
		c.DefaultStoreType = StoreWinCCOA
		bad(c)
		if err := c.Validate(); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
	// The overrides fall back to DefaultStoreType when not set.
	pg := Default()
	pg.DefaultStoreType = StorePostgres
	if err := pg.Validate(); err != nil || pg.QueueStore() != StorePostgres || pg.SessionStore() != StorePostgres {
		t.Errorf("POSTGRES default: %v queue %s", err, pg.QueueStore())
	}
	sq := Default()
	sq.UserStoreType = StoreWinCCOA
	if err := sq.Validate(); err != nil || !sq.UsesWinCCOaStores() {
		t.Errorf("UserStoreType WINCCOA: %v", err)
	}
}

func TestValidateClientBufferSizes(t *testing.T) {
	cfg := Default()
	cfg.ClientWriteQueueSize, cfg.ClientReadBufferSize, cfg.ClientWriteBufferSize = 1024, 8192, 8192
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	cfg.ClientReadBufferSize = -1
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "ClientReadBufferSize") {
		t.Fatalf("negative ClientReadBufferSize: err = %v", err)
	}
}

func TestDashboardBranding(t *testing.T) {
	t.Run("loads from YAML", func(t *testing.T) {
		tmp := filepath.Join(t.TempDir(), "config.yaml")
		yaml := []byte("Dashboard:\n  Branding:\n    Brand: nexusmq\n    ProductName: WinCCMQ\n")
		if err := os.WriteFile(tmp, yaml, 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(tmp)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		b := cfg.Dashboard.Branding
		if b.IsZero() || b.Brand != "nexusmq" || b.ProductName != "WinCCMQ" {
			t.Fatalf("unexpected branding: %+v", b)
		}
		if !cfg.Dashboard.Enabled {
			t.Fatal("Dashboard.Enabled default lost")
		}
	})

	t.Run("default is unbranded", func(t *testing.T) {
		if !Default().Dashboard.Branding.IsZero() {
			t.Fatal("expected no branding by default")
		}
	})

	t.Run("brand is case-insensitive", func(t *testing.T) {
		cfg := Default()
		cfg.Dashboard.Branding.Brand = "NexusMQ"
		if err := cfg.Validate(); err != nil {
			t.Fatalf("Validate: %v", err)
		}
	})

	t.Run("unknown brand is rejected", func(t *testing.T) {
		cfg := Default()
		cfg.Dashboard.Branding.Brand = "acme"
		err := cfg.Validate()
		if err == nil || !strings.Contains(err.Error(), "Dashboard.Branding.Brand") {
			t.Fatalf("expected Brand validation error, got %v", err)
		}
	})
}

func TestValidateRateLimits(t *testing.T) {
	t.Run("default is unlimited", func(t *testing.T) {
		cfg := Default()
		if cfg.MaxPublishRate != 0 || cfg.MaxSubscribeRate != 0 {
			t.Fatalf("expected 0 defaults, got publish=%d subscribe=%d", cfg.MaxPublishRate, cfg.MaxSubscribeRate)
		}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("Validate: %v", err)
		}
	})

	t.Run("loads from YAML", func(t *testing.T) {
		tmp := filepath.Join(t.TempDir(), "config.yaml")
		data := []byte("MaxPublishRate: 1000\nMaxSubscribeRate: 2500\n")
		if err := os.WriteFile(tmp, data, 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(tmp)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if cfg.MaxPublishRate != 1000 || cfg.MaxSubscribeRate != 2500 {
			t.Fatalf("unexpected rates: publish=%d subscribe=%d", cfg.MaxPublishRate, cfg.MaxSubscribeRate)
		}
	})

	t.Run("negative publish rate rejected", func(t *testing.T) {
		cfg := Default()
		cfg.MaxPublishRate = -1
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected validation error for negative MaxPublishRate")
		}
	})

	t.Run("negative subscribe rate rejected", func(t *testing.T) {
		cfg := Default()
		cfg.MaxSubscribeRate = -5
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected validation error for negative MaxSubscribeRate")
		}
	})
}

package project

import (
	"strings"
	"testing"
)

func TestVhostHardensProjectsNginxServesFilesFor(t *testing.T) {
	for _, runtime := range []Runtime{RuntimePHP, RuntimeStatic} {
		conf, err := buildNginxConfig(vhostConfig{
			Name:       "example",
			Path:       "/var/www/example",
			Domains:    []string{"example.com"},
			Runtime:    runtime,
			PHPVersion: "8.3",
			PHPSocket:  "/run/php/php8.3-fpm-example.sock",
			SharedLogs: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			"    charset utf-8;\n",
			"    server_tokens off;\n",
			"    add_header X-Frame-Options \"SAMEORIGIN\" always;\n",
			"    add_header X-Content-Type-Options \"nosniff\" always;\n",
			"    location ~ /\\.(?!well-known) {\n        deny all;\n    }\n",
		} {
			if !strings.Contains(conf, want) {
				t.Fatalf("%s vhost missing %q:\n%s", runtime, want, conf)
			}
		}
	}
}

func TestDotfileDenyComesBeforePHP(t *testing.T) {
	conf, err := buildNginxConfig(vhostConfig{
		Name:       "example",
		Path:       "/var/www/example",
		Domains:    []string{"example.com"},
		Runtime:    RuntimePHP,
		PHPVersion: "8.3",
		PHPSocket:  "/run/php/php8.3-fpm-example.sock",
		Redirects:  []Redirect{{ID: "abcd1234", Source: "/old", Destination: "/new", Code: 301}},
	})
	if err != nil {
		t.Fatal(err)
	}
	deny := strings.Index(conf, "location ~ /\\.(?!well-known)")
	php := strings.Index(conf, "location ~ \\.php$")
	redirect := strings.Index(conf, "location = /old")
	if deny < 0 || php < 0 || redirect < 0 || deny > php {
		t.Fatalf("the dotfile rule must come before the PHP location (nginx uses the first matching regex):\n%s", conf)
	}
}

func TestProxiedAppsKeepTheirOwnHeaders(t *testing.T) {
	for _, runtime := range []Runtime{RuntimeNode, RuntimeRuby} {
		conf, err := buildNginxConfig(vhostConfig{
			Name:      "example",
			Path:      "/var/www/example",
			Domains:   []string{"example.com"},
			Runtime:   runtime,
			ProxyPort: 3000,
		})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(conf, "add_header") || strings.Contains(conf, "deny all") {
			t.Fatalf("%s vhost should leave headers and paths to the app:\n%s", runtime, conf)
		}
	}
}

func TestHTTPSRedirectBlockIsNotHardened(t *testing.T) {
	conf, err := buildNginxConfig(vhostConfig{
		Name:    "example",
		Path:    "/var/www/example",
		Domains: []string{"example.com"},
		Runtime: RuntimeStatic,
		SSL:     &SSLState{CertificateName: "example.com", RedirectHTTP: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(conf, "server_tokens off;"); got != 1 {
		t.Fatalf("want hardening only in the HTTPS server, got %d:\n%s", got, conf)
	}
}

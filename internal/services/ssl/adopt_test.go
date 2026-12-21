package ssl

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	executil "abstrax/internal/exec"
	"abstrax/internal/services/project"
)

// writeLineage writes a full certbot lineage: cert, chain and key.
func (h *harness) writeLineage(certName string, notAfter time.Time, dns ...string) {
	h.t.Helper()
	h.writeCert(certName, notAfter, dns...)
	dir := filepath.Join(h.le, "live", certName)
	pem, err := os.ReadFile(filepath.Join(dir, "cert.pem"))
	if err != nil {
		h.t.Fatal(err)
	}
	for file, data := range map[string][]byte{"fullchain.pem": pem, "privkey.pem": []byte("key")} {
		if err := os.WriteFile(filepath.Join(dir, file), data, 0600); err != nil {
			h.t.Fatal(err)
		}
	}
}

func TestAdoptRecordsExistingCertificateAndRendersTLS(t *testing.T) {
	h := newHarness(t)
	h.addProject("example", []string{"example.com", "www.example.com"}, nil)
	expiry := fixedNow.Add(40 * 24 * time.Hour)
	h.writeLineage("example.com", expiry, "example.com", "www.example.com")

	err := h.svc.Adopt(context.Background(), AdoptOptions{
		ProjectName:  "example",
		CertName:     "example.com",
		RedirectHTTP: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if h.indexOf("certbot") != -1 {
		t.Fatalf("adopt must not run certbot: %v", h.commands())
	}

	st, err := h.proj.Info(context.Background(), "example")
	if err != nil {
		t.Fatal(err)
	}
	if !st.SSLEnabled || st.SSL == nil || st.SSL.CertificateName != "example.com" || !st.SSL.RedirectHTTP {
		t.Fatalf("state = %#v ssl = %#v", st, st.SSL)
	}
	if !reflectEqualStrings(st.SSL.Domains, []string{"example.com", "www.example.com"}) {
		t.Fatalf("domains = %v", st.SSL.Domains)
	}
	if !st.SSL.ExpiresAt.Equal(expiry) || !st.SSL.IssuedAt.Equal(expiry.Add(-90*24*time.Hour)) {
		t.Fatalf("issued %v expires %v", st.SSL.IssuedAt, st.SSL.ExpiresAt)
	}

	conf, err := os.ReadFile(st.VhostPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"listen 443 ssl;", filepath.ToSlash(filepath.Join(h.le, "live", "example.com", "fullchain.pem"))} {
		if !strings.Contains(string(conf), want) {
			t.Fatalf("vhost missing %q:\n%s", want, conf)
		}
	}
}

func TestAdoptWithoutVhostOnlyRecordsState(t *testing.T) {
	h := newHarness(t)
	h.addProject("example", []string{"example.com"}, func(st *project.State) { st.VhostPath = "" })
	h.writeLineage("example.com", fixedNow.Add(60*24*time.Hour), "example.com", "www.example.com")

	err := h.svc.Adopt(context.Background(), AdoptOptions{
		ProjectName:  "example",
		CertName:     "example.com",
		Domains:      []string{"example.com", " "},
		RedirectHTTP: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(h.commands()) != 0 {
		t.Fatalf("no commands expected without a vhost: %v", h.commands())
	}

	st, _ := h.proj.Info(context.Background(), "example")
	if !st.SSLEnabled || st.SSL.RedirectHTTP || !reflectEqualStrings(st.SSL.Domains, []string{"example.com"}) {
		t.Fatalf("ssl = %#v", st.SSL)
	}
}

func TestAdoptRefusesMissingOrInvalidCertificate(t *testing.T) {
	h := newHarness(t)
	h.addProject("example", []string{"example.com"}, nil)
	h.writeCert("nokey", fixedNow.Add(time.Hour), "example.com")

	for _, name := range []string{"missing", "nokey", "../etc", ""} {
		if err := h.svc.Adopt(context.Background(), AdoptOptions{ProjectName: "example", CertName: name}); err == nil {
			t.Fatalf("adopting %q should fail", name)
		}
	}

	st, _ := h.proj.Info(context.Background(), "example")
	if st.SSLEnabled || st.SSL != nil {
		t.Fatalf("state changed: %#v", st.SSL)
	}
}

func TestAdoptKeepsPreviousStateWhenNginxRejectsVhost(t *testing.T) {
	h := newHarness(t)
	h.addProject("example", []string{"example.com"}, nil)
	h.writeLineage("example.com", fixedNow.Add(60*24*time.Hour), "example.com")
	h.handler = func(name string, args []string) (executil.Result, error) {
		if name == "nginx" && len(args) > 0 && args[0] == "-t" {
			return executil.Result{Stderr: "bad"}, errors.New("exit status 1")
		}
		return executil.Result{}, nil
	}

	if err := h.svc.Adopt(context.Background(), AdoptOptions{ProjectName: "example", CertName: "example.com"}); err == nil {
		t.Fatal("expected an error")
	}

	st, _ := h.proj.Info(context.Background(), "example")
	if st.SSLEnabled || st.SSL == nil || st.SSL.LastError == "" {
		t.Fatalf("ssl_enabled %v ssl %#v", st.SSLEnabled, st.SSL)
	}
}

package appstoreserver

import (
	"bytes"
	"crypto/x509"
	"reflect"
	"testing"
)

func TestClientConfigInitDefaultRootCertificates(t *testing.T) {
	cfg := &ClientConfig{}
	if err := cfg.Init(); err != nil {
		t.Fatalf("Init() returned unexpected error: %v", err)
	}

	if len(cfg.RootCertificates) != 3 {
		t.Fatalf("expected 3 default root certificates, got %d", len(cfg.RootCertificates))
	}

	expectedCNs := []string{
		"Apple Root CA",
		"Apple Root CA - G2",
		"Apple Root CA - G3",
	}

	for i, der := range cfg.RootCertificates {
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatalf("failed to parse default root certificate %d as DER: %v", i, err)
		}
		if !cert.IsCA {
			t.Errorf("certificate %d (%s) IsCA = false, want true", i, cert.Subject.CommonName)
		}
		if cert.Subject.CommonName != expectedCNs[i] {
			t.Errorf("certificate %d CommonName = %q, want %q", i, cert.Subject.CommonName, expectedCNs[i])
		}
	}

	originalFirstByte := cfg.RootCertificates[0][0]
	cfg.RootCertificates[0][0] ^= 0xff

	cfg2 := &ClientConfig{}
	if err := cfg2.Init(); err != nil {
		t.Fatalf("second Init() returned unexpected error: %v", err)
	}
	if cfg2.RootCertificates[0][0] != originalFirstByte {
		t.Fatalf("mutating RootCertificates affected subsequent Init() calls")
	}
}

func TestClientConfigInitCustomRootCertificates(t *testing.T) {
	customCert := []byte("custom-der-cert")
	cfg := &ClientConfig{
		RootCertificates: [][]byte{customCert},
	}
	if err := cfg.Init(); err != nil {
		t.Fatalf("Init() returned unexpected error: %v", err)
	}

	if len(cfg.RootCertificates) != 1 {
		t.Fatalf("expected 1 custom root certificate, got %d", len(cfg.RootCertificates))
	}
	if !bytes.Equal(cfg.RootCertificates[0], customCert) || !reflect.DeepEqual(cfg.RootCertificates, [][]byte{customCert}) {
		t.Fatalf("custom root certificates were unexpectedly modified: got %v", cfg.RootCertificates)
	}
}

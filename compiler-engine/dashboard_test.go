package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDashboardStatus(t *testing.T) {
	req, err := http.NewRequest("GET", "/api/status", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleStatus)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var resp StatusResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if resp.Version == "" {
		t.Errorf("Expected non-empty version in status response")
	}
	if len(resp.RuntimeHeaders) == 0 {
		t.Errorf("Expected runtime headers list in status response")
	}
	for _, want := range []string{"FileIO.h", "GC.h", "Runtime.h"} {
		found := false
		for _, h := range resp.RuntimeHeaders {
			if h == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected runtime headers to include %s, got %v", want, resp.RuntimeHeaders)
		}
	}
}

func TestDashboardTranspile(t *testing.T) {
	javaSrc := `
public class PingApp {
    public int ping() {
        return 42;
    }
}
`
	reqBody, _ := json.Marshal(TranspileRequest{Source: javaSrc})
	req, err := http.NewRequest("POST", "/api/transpile", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleTranspileSnippet)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var resp TranspileResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to decode transpile response: %v", err)
	}

	if !resp.Success {
		t.Fatalf("Expected transpile success, got error: %s", resp.Error)
	}
	if !strings.Contains(resp.Header, "class PingApp : public java::lang::Object") {
		t.Errorf("Expected PingApp class declaration in header, got:\n%s", resp.Header)
	}
	if !strings.Contains(resp.Cpp, "int32_t PingApp::ping()") {
		t.Errorf("Expected ping method definition in cpp, got:\n%s", resp.Cpp)
	}
}

func TestDashboardTranspileEmptySource(t *testing.T) {
	reqBody, _ := json.Marshal(TranspileRequest{Source: "   "})
	req, err := http.NewRequest("POST", "/api/transpile", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	http.HandlerFunc(handleTranspileSnippet).ServeHTTP(rr, req)

	var resp TranspileResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to decode transpile response: %v", err)
	}
	if resp.Success {
		t.Errorf("Expected failure for empty source, got success")
	}
	if !strings.Contains(resp.Error, "empty Java source") {
		t.Errorf("Expected empty-source diagnostic, got: %q", resp.Error)
	}
}

func TestDashboardTranspileSyntaxError(t *testing.T) {
	broken := "public class Broken { public void foo( { } }"
	reqBody, _ := json.Marshal(TranspileRequest{Source: broken})
	req, err := http.NewRequest("POST", "/api/transpile", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	http.HandlerFunc(handleTranspileSnippet).ServeHTTP(rr, req)

	var resp TranspileResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to decode transpile response: %v", err)
	}
	if resp.Success {
		t.Fatalf("Expected syntax-error failure, got success with header:\n%s", resp.Header)
	}
	if !strings.Contains(resp.Error, "syntax error") {
		t.Errorf("Expected syntax-error diagnostic, got: %q", resp.Error)
	}
}

func TestSyntaxErrorCollector(t *testing.T) {
	c := newSyntaxErrorCollector()
	if err := c.Err(); err != nil {
		t.Fatalf("Expected nil error for clean parse, got: %v", err)
	}
	c.SyntaxError(nil, nil, 3, 7, "mismatched input", nil)
	if err := c.Err(); err == nil {
		t.Fatalf("Expected diagnostic error after SyntaxError, got nil")
	} else if !strings.Contains(err.Error(), "line 3:7") {
		t.Errorf("Expected line:col in diagnostic, got: %v", err)
	}
}

func TestGetProjectVersionCanonical(t *testing.T) {
	v, err := getProjectVersion()
	if err != nil {
		t.Fatalf("Expected canonical VERSION read, got error: %v", err)
	}
	if !strings.HasPrefix(v, "v") || len(v) < 2 {
		t.Errorf("Expected v-prefixed version from canonical file, got: %q", v)
	}
}

package ngrokgin

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func endpoint(url string, pooling bool) Endpoint {
	return Endpoint{
		Router: gin.New(),
		Config: Config{URL: url, Pooling: pooling},
	}
}

func TestBindingValuesMatchNgrokValidValues(t *testing.T) {
	cases := map[Binding]string{
		BindingPublic:     "public",
		BindingInternal:   "internal",
		BindingKubernetes: "kubernetes",
	}
	for binding, want := range cases {
		if string(binding) != want {
			t.Errorf("Binding %v = %q, want %q", binding, string(binding), want)
		}
	}
}

func TestSingleEndpointNeverErrors(t *testing.T) {
	if err := validateConfigs([]Endpoint{endpoint("", false)}); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestDistinctURLsNeverError(t *testing.T) {
	endpoints := []Endpoint{endpoint("a.ngrok.app", false), endpoint("b.ngrok.app", false)}
	if err := validateConfigs(endpoints); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestTwoURLLessEndpointsWithoutPoolingError(t *testing.T) {
	endpoints := []Endpoint{endpoint("", false), endpoint("", false)}
	err := validateConfigs(endpoints)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !strings.Contains(err.Error(), "account's default dev domain") {
		t.Errorf("error message %q missing expected phrase", err.Error())
	}
}

func TestTwoEndpointsSharingAURLWithoutPoolingError(t *testing.T) {
	endpoints := []Endpoint{endpoint("a.ngrok.app", false), endpoint("a.ngrok.app", false)}
	err := validateConfigs(endpoints)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !strings.Contains(err.Error(), "a.ngrok.app") {
		t.Errorf("error message %q missing expected url", err.Error())
	}
}

func TestPoolingOnEveryCollidingEntryDoesNotError(t *testing.T) {
	endpoints := []Endpoint{endpoint("", true), endpoint("", true)}
	if err := validateConfigs(endpoints); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestPoolingOnOnlySomeCollidingEntriesStillErrors(t *testing.T) {
	endpoints := []Endpoint{endpoint("", true), endpoint("", false)}
	if err := validateConfigs(endpoints); err == nil {
		t.Error("expected an error, got nil")
	}
}

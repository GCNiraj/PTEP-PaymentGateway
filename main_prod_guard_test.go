package main

import "testing"

func TestIsProductionEnvironmentReadsEveryPlatformSwitch(t *testing.T) {
	for _, key := range []string{"ENVIRONMENT", "APP_ENV", "NODE_ENV"} {
		t.Setenv("ENVIRONMENT", "")
		t.Setenv("APP_ENV", "")
		t.Setenv("NODE_ENV", "")
		t.Setenv(key, "production")
		if !isProductionEnvironment() {
			t.Fatalf("%s=production must count as production", key)
		}
	}
	t.Setenv("ENVIRONMENT", "development")
	t.Setenv("APP_ENV", "")
	t.Setenv("NODE_ENV", "")
	if isProductionEnvironment() {
		t.Fatal("development must not count as production")
	}
}

func TestHostOnlyNeverLeaksAPathOrQuery(t *testing.T) {
	cases := map[string]string{
		"https://internal-gateway.sit.digitalkidu.bt:8082/uat/stripe/": "internal-gateway.sit.digitalkidu.bt:8082",
		"https://pay.example.bt/api/dkpg?key=secret":                   "pay.example.bt",
		"http://127.0.0.1:4199":                                        "127.0.0.1:4199",
	}
	for in, want := range cases {
		if got := hostOnly(in); got != want {
			t.Fatalf("hostOnly(%q) = %q, want %q", in, got, want)
		}
	}
}

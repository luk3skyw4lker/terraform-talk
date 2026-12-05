package main

import "testing"

func TestDeploymentInfoReadsEnv(t *testing.T) {
	t.Setenv("K_SERVICE", "agent")
	t.Setenv("K_REVISION", "agent-00001-abc")
	t.Setenv("GOOGLE_CLOUD_LOCATION", "global")
	t.Setenv("REGION", "us-central1")
	t.Setenv("GOOGLE_CLOUD_PROJECT", "meu-projeto")

	got, err := deploymentInfo(nil, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	want := DeploymentInfo{Service: "agent", Revision: "agent-00001-abc", Region: "us-central1", Project: "meu-projeto"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestDeploymentInfoOutsideCloudRun(t *testing.T) {
	t.Setenv("K_SERVICE", "")
	got, _ := deploymentInfo(nil, struct{}{})
	if got.Service != "local (fora do Cloud Run)" {
		t.Fatalf("Service = %q", got.Service)
	}
}

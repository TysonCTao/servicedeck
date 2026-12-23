package domain

import (
	"encoding/json"
	"testing"
)

func TestExecutionLogMarshalsServiceKeys(t *testing.T) {
	raw, err := json.Marshal(ExecutionLog{ServiceID: "id", ServiceName: "name", ServiceType: "nginx"})
	if err != nil {
		t.Fatalf("marshal log: %v", err)
	}

	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal marshaled log: %v", err)
	}
	if fields["serviceId"] != "id" || fields["serviceName"] != "name" || fields["serviceType"] != "nginx" {
		t.Fatalf("service keys missing: %v", fields)
	}
}

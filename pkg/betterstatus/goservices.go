// Package betterstatus — goservices.go defines the predefined set of
// service monitors and the helpers used to template their URLs from a
// target domain before submitting them to the BetterStack API.
package betterstatus

import (
	"encoding/json"
	"fmt"
	"strings"
	"text/template"
)

type GoServiceDomain struct {
	FQDN string
}

type GoMonitorPayload CreateMonitorPayload

var goServices_ []GoMonitorPayload = []GoMonitorPayload{
	{
		Name: "RPC Node HTTP",
		URL:  "https://rpc.{{.FQDN}}/health",
	},
}

func (gp GoMonitorPayload) MarshalJSON() ([]byte, error) {
	return json.Marshal(CreateMonitorPayload(gp))
}

func (gp *GoMonitorPayload) ApplyPrefix(prefix string) *GoMonitorPayload {
	gp.Name = fmt.Sprintf("%s - %s", prefix, gp.Name)
	return gp
}

func (gp *GoMonitorPayload) GetUrlFromTemplate(domain GoServiceDomain) error {
	t, err := template.New("Monitor Name").Parse(gp.URL)
	if err != nil {
		return fmt.Errorf("Error parsing template: %w", err)
	}
	// Use strings.Builder to capture the output of the template
	var builder strings.Builder
	err = t.Execute(&builder, domain)
	if err != nil {
		return fmt.Errorf("Error executing template: %w", err)
	}

	// The output of the template is now in builder
	gp.URL = builder.String()
	return nil
}

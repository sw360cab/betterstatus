package betterstatus

import (
	"fmt"
	"net/http"

	"github.com/sw360cab/betterstatus/pkg/cmd"
)

// Collect services info
func collectServices(fqdn string, additionalPath string) ([]GoMonitorPayload, error) {
	goServices := goServices_
	// Fulfill Templates
	for index := range goServices {
		err := goServices[index].GetUrlFromTemplate(GoServiceDomain{
			FQDN: fqdn,
		})
		if err != nil {
			return nil, err
		}
	}

	// Read additional services
	if additionalPath != "" {
		additionalServices, err := UnmarshallServicesFromFile(additionalPath)
		if err != nil {
			return nil, err
		}

		for _, extraService := range additionalServices {
			goServices = append(goServices, GoMonitorPayload(extraService))
		}
	}
	return goServices, nil
}

// create monitor group apis
func createMonitorsAndStatusPageEntries(
	apiCaller BetterStackApiCaller,
	cfg *cmd.ApiCallerCfg,
	monitorGroupId string,
	pageSectiondId string) error {
	// Collect services
	goServices, err := collectServices(cfg.MonitorFqdn, cfg.AdditionalPath)
	if err != nil {
		return err
	}

	var createMonitorResp CreateMonitorResponse
	for _, goService := range goServices {
		createMonitorResp = CreateMonitorResponse{}
		// Add group
		goService.MonitorGroupID = monitorGroupId
		// Create Monitor
		err := apiCaller.DoRequest(
			BetterStackApiSet[CreateMonitor],
			*goService.ApplyPrefix(cfg.MonitorPrefixName),
			&createMonitorResp,
		)

		if err != nil { // silently catch error
			fmt.Println("%w", err)
			continue
		}
		err = apiCaller.DoRequest(
			BetterStackApiSet[CreateStatusPageResource],
			CreateStatusPageResourcePayload{
				PublicName:        goService.Name,
				ResourceID:        createMonitorResp.Data.ID,
				StatusPageSection: pageSectiondId,
			},
			// useless response
			&CreateStatusPageSectionResponse{},
		)

		if err != nil { // silently catch error
			fmt.Println("%w", err)
			continue
		}
	}
	return nil
}

// Handles Monitor creations api calls
func HandleBetterStackApis(cfg *cmd.ApiCallerCfg) error {
	apiCaller := BetterStackApiCaller{
		BaseUrl:   BetterStackApiBaseEndpoint,
		AuthToken: cfg.AuthToken,
		Client:    &http.Client{},
	}

	// Create Monitor Group
	var monitorGroupObj CreateMonitorGroupResponse
	err := apiCaller.DoRequest(
		BetterStackApiSet[CreateMonitorGroup],
		CreateMonitorGroupPayload{
			Name: cfg.MonitorGroupName,
		},
		&monitorGroupObj,
	)

	if err != nil {
		return err
	}

	// Create Section
	var pageSectionObj CreateStatusPageSectionResponse
	err = apiCaller.DoRequest(
		BetterStackApiSet[CreateStatusPageSection],
		CreateStatusPageSectionPayload{
			Name:     cfg.MonitorFqdn,
			Position: 3,
		},
		&pageSectionObj,
	)

	if err != nil {
		return err
	}

	return createMonitorsAndStatusPageEntries(
		apiCaller,
		cfg,
		monitorGroupObj.Data.ID,
		pageSectionObj.Data.ID,
	)
}

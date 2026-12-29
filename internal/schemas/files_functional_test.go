//go:build !unit && !integration

package schemas_test

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// oneWay is the only message without an answer (OCPP 2.1 Part 4, section
// 4.2.4). Its schema has no suffix.
const oneWay = "NotifyPeriodicEventStream"

// The ends of the names of the files, after the action.
const (
	plain    = ".json"
	request  = "Request.json"
	response = "Response.json"
)

// The messages of each version, as the spec lists them.
const (
	// OCPP 1.6, chapter 6, and the Security Whitepaper, chapter 5.
	actions16 = `
		Authorize BootNotification CancelReservation CertificateSigned
		ChangeAvailability ChangeConfiguration ClearCache
		ClearChargingProfile DataTransfer DeleteCertificate
		DiagnosticsStatusNotification ExtendedTriggerMessage
		FirmwareStatusNotification GetCompositeSchedule GetConfiguration
		GetDiagnostics GetInstalledCertificateIds GetLocalListVersion
		GetLog Heartbeat InstallCertificate LogStatusNotification
		MeterValues RemoteStartTransaction RemoteStopTransaction
		ReserveNow Reset SecurityEventNotification SendLocalList
		SetChargingProfile SignCertificate
		SignedFirmwareStatusNotification SignedUpdateFirmware
		StartTransaction StatusNotification StopTransaction TriggerMessage
		UnlockConnector UpdateFirmware
	`
	// OCPP 2.0.1 Part 2, Messages, chapter 1.
	actions201 = `
		Authorize BootNotification CancelReservation CertificateSigned
		ChangeAvailability ClearCache ClearChargingProfile
		ClearDisplayMessage ClearVariableMonitoring ClearedChargingLimit
		CostUpdated CustomerInformation DataTransfer DeleteCertificate
		FirmwareStatusNotification Get15118EVCertificate GetBaseReport
		GetCertificateStatus GetChargingProfiles GetCompositeSchedule
		GetDisplayMessages GetInstalledCertificateIds GetLocalListVersion
		GetLog GetMonitoringReport GetReport GetTransactionStatus
		GetVariables Heartbeat InstallCertificate LogStatusNotification
		MeterValues NotifyChargingLimit NotifyCustomerInformation
		NotifyDisplayMessages NotifyEVChargingNeeds
		NotifyEVChargingSchedule NotifyEvent NotifyMonitoringReport
		NotifyReport PublishFirmware PublishFirmwareStatusNotification
		ReportChargingProfiles RequestStartTransaction
		RequestStopTransaction ReservationStatusUpdate ReserveNow Reset
		SecurityEventNotification SendLocalList SetChargingProfile
		SetDisplayMessage SetMonitoringBase SetMonitoringLevel
		SetNetworkProfile SetVariableMonitoring SetVariables
		SignCertificate StatusNotification TransactionEvent TriggerMessage
		UnlockConnector UnpublishFirmware UpdateFirmware
	`
	// OCPP 2.1 Part 2, Messages, chapter 1.
	actions21 = `
		AFRRSignal AdjustPeriodicEventStream Authorize BatterySwap
		BootNotification CancelReservation CertificateSigned
		ChangeAvailability ChangeTransactionTariff ClearCache
		ClearChargingProfile ClearDERControl ClearDisplayMessage
		ClearTariffs ClearVariableMonitoring ClearedChargingLimit
		ClosePeriodicEventStream CostUpdated CustomerInformation
		DataTransfer DeleteCertificate FirmwareStatusNotification
		Get15118EVCertificate GetBaseReport GetCertificateChainStatus
		GetCertificateStatus GetChargingProfiles GetCompositeSchedule
		GetDERControl GetDisplayMessages GetInstalledCertificateIds
		GetLocalListVersion GetLog GetMonitoringReport
		GetPeriodicEventStream GetReport GetTariffs GetTransactionStatus
		GetVariables Heartbeat InstallCertificate LogStatusNotification
		MeterValues NotifyAllowedEnergyTransfer NotifyChargingLimit
		NotifyCustomerInformation NotifyDERAlarm NotifyDERStartStop
		NotifyDisplayMessages NotifyEVChargingNeeds
		NotifyEVChargingSchedule NotifyEvent NotifyMonitoringReport
		NotifyPeriodicEventStream NotifyPriorityCharging NotifyReport
		NotifySettlement NotifyWebPaymentStarted OpenPeriodicEventStream
		PublishFirmware PublishFirmwareStatusNotification
		PullDynamicScheduleUpdate ReportChargingProfiles ReportDERControl
		RequestBatterySwap RequestStartTransaction RequestStopTransaction
		ReservationStatusUpdate ReserveNow Reset SecurityEventNotification
		SendLocalList SetChargingProfile SetDERControl SetDefaultTariff
		SetDisplayMessage SetMonitoringBase SetMonitoringLevel
		SetNetworkProfile SetVariableMonitoring SetVariables
		SignCertificate StatusNotification TransactionEvent TriggerMessage
		UnlockConnector UnpublishFirmware UpdateDynamicSchedule
		UpdateFirmware UsePriorityCharging VatNumberValidation
	`
)

// filesOf returns the names of the two schemas of each action, in order.
func filesOf(actions, request string) []string {
	var names []string

	for action := range strings.FieldsSeq(actions) {
		if action == oneWay {
			names = append(names, action+plain)
		} else {
			names = append(names, action+request, action+response)
		}
	}

	slices.Sort(names)

	return names
}

// Each message of the spec has its schemas, and there is no other schema. The
// tests of the APIs go through the schemas, so none sees a message that has no
// schema here.
func TestFiles_everyMessage(t *testing.T) {
	t.Parallel()

	for folder, want := range map[string][]string{
		"ocpp16":  filesOf(actions16, plain),
		"ocpp201": filesOf(actions201, request),
		"ocpp21":  filesOf(actions21, request),
	} {
		entries, err := os.ReadDir(folder)
		if err != nil {
			t.Fatal(err)
		}

		got := make([]string, len(entries))
		for index, entry := range entries {
			got[index] = entry.Name()
		}

		if !slices.Equal(got, want) {
			t.Errorf("%s has %v, want %v", folder, got, want)
		}
	}
}

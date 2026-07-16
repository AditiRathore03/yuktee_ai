package tests

import (
	"encoding/json"
	"testing"

	"yuktee-lead-engine/models"
	"yuktee-lead-engine/service"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestDecisionEngine(t *testing.T) {
	leadID := uuid.New()

	voiceAnswered, _ := json.Marshal(service.VoicePayload{Outcome: "answered"})
	voiceNoAnswer, _ := json.Marshal(service.VoicePayload{Outcome: "no_answer"})
	voiceBusy, _ := json.Marshal(service.VoicePayload{Outcome: "busy"})

	whatsappDelivered, _ := json.Marshal(service.WhatsappPayload{Status: "delivered"})
	whatsappReplied, _ := json.Marshal(service.WhatsappPayload{Status: "read", Reply: "Interested"})
	whatsappNotDelivered, _ := json.Marshal(service.WhatsappPayload{Status: "not_delivered"})

	intentHigh, _ := json.Marshal(service.IntentPayload{Label: models.IntentHigh, Revision: 1})
	intentLow, _ := json.Marshal(service.IntentPayload{Label: models.IntentLow, Revision: 1})
	intentLowRev2, _ := json.Marshal(service.IntentPayload{Label: models.IntentLow, Revision: 2})

	tests := []struct {
		name           string
		signals        []models.Signal
		expectedIntent string
		expectedAction string
	}{
		{
			name: "Only intent -> no action yet",
			signals: []models.Signal{
				{Source: models.SourceIntent, Payload: intentHigh},
			},
			expectedIntent: models.IntentHigh,
			expectedAction: "",
		},
		{
			name: "Answered + High -> assign_to_sales",
			signals: []models.Signal{
				{Source: models.SourceVoice, Payload: voiceAnswered},
				{Source: models.SourceIntent, Payload: intentHigh},
			},
			expectedIntent: models.IntentHigh,
			expectedAction: models.ActionAssignToSales,
		},
		{
			name: "Answered + Low -> retry_whatsapp (business assumption)",
			signals: []models.Signal{
				{Source: models.SourceVoice, Payload: voiceAnswered},
				{Source: models.SourceIntent, Payload: intentLow},
			},
			expectedIntent: models.IntentLow,
			expectedAction: models.ActionRetryWhatsapp,
		},
		{
			name: "No answer + WhatsApp replied + High -> assign_to_sales",
			signals: []models.Signal{
				{Source: models.SourceVoice, Payload: voiceNoAnswer},
				{Source: models.SourceWhatsapp, Payload: whatsappReplied},
				{Source: models.SourceIntent, Payload: intentHigh},
			},
			expectedIntent: models.IntentHigh,
			expectedAction: models.ActionAssignToSales,
		},
		{
			name: "No answer + WhatsApp delivered -> retry_whatsapp",
			signals: []models.Signal{
				{Source: models.SourceVoice, Payload: voiceNoAnswer},
				{Source: models.SourceWhatsapp, Payload: whatsappDelivered},
				{Source: models.SourceIntent, Payload: intentHigh}, // Intent shouldn't matter
			},
			expectedIntent: models.IntentHigh,
			expectedAction: models.ActionRetryWhatsapp,
		},
		{
			name: "No answer + WhatsApp not_delivered + Low -> mark_unreachable",
			signals: []models.Signal{
				{Source: models.SourceVoice, Payload: voiceNoAnswer},
				{Source: models.SourceWhatsapp, Payload: whatsappNotDelivered},
				{Source: models.SourceIntent, Payload: intentLow},
			},
			expectedIntent: models.IntentLow,
			expectedAction: models.ActionMarkUnreachable,
		},
		{
			name: "Busy -> retry_whatsapp",
			signals: []models.Signal{
				{Source: models.SourceVoice, Payload: voiceBusy},
				{Source: models.SourceIntent, Payload: intentHigh}, // Intent shouldn't matter
			},
			expectedIntent: models.IntentHigh,
			expectedAction: models.ActionRetryWhatsapp,
		},
		{
			name: "Intent revision: High (rev1) to Low (rev2) with Answered -> retry_whatsapp",
			signals: []models.Signal{
				{Source: models.SourceIntent, Payload: intentHigh},
				{Source: models.SourceVoice, Payload: voiceAnswered},
				{Source: models.SourceIntent, Payload: intentLowRev2},
			},
			expectedIntent: models.IntentLow,
			expectedAction: models.ActionRetryWhatsapp,
		},
		{
			name: "Answered + WhatsApp (Superseded) + High -> assign_to_sales",
			signals: []models.Signal{
				{Source: models.SourceIntent, Payload: intentHigh},
				{Source: models.SourceVoice, Payload: voiceAnswered},
				{Source: models.SourceWhatsapp, Payload: whatsappDelivered, Superseded: true},
			},
			expectedIntent: models.IntentHigh,
			expectedAction: models.ActionAssignToSales,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := range tt.signals {
				tt.signals[i].LeadID = leadID
			}

			intent, action := service.Decide(tt.signals)

			assert.Equal(t, tt.expectedIntent, intent, "Intent mismatch")
			assert.Equal(t, tt.expectedAction, action, "Action mismatch")
		})
	}
}

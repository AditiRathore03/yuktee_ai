package service

import (
	"encoding/json"

	"yuktee-lead-engine/models"
)

type VoicePayload struct {
	Outcome string `json:"outcome"`
}

type WhatsappPayload struct {
	Status string `json:"status"`
	Reply  string `json:"reply"`
}

type IntentPayload struct {
	Label    string `json:"label"`
	Revision int    `json:"revision"`
}

// Decide evaluates signals and returns the new intent and action.
// If there aren't enough signals to decide an action, it returns the current intent and an empty action.
func Decide(signals []models.Signal) (intent string, action string) {
	var voice *VoicePayload
	var whatsapp *WhatsappPayload
	var intentPayload *IntentPayload

	// Find the signals (ignoring superseded ones)
	// For intent, find the one with the highest revision
	for _, sig := range signals {
		if sig.Superseded {
			continue
		}

		switch sig.Source {
		case models.SourceVoice:
			var vp VoicePayload
			if err := json.Unmarshal(sig.Payload, &vp); err == nil {
				voice = &vp
			}
		case models.SourceWhatsapp:
			var wp WhatsappPayload
			if err := json.Unmarshal(sig.Payload, &wp); err == nil {
				whatsapp = &wp
			}
		case models.SourceIntent:
			var ip IntentPayload
			if err := json.Unmarshal(sig.Payload, &ip); err == nil {
				if intentPayload == nil || ip.Revision > intentPayload.Revision {
					intentPayload = &ip
				}
			}
		}
	}

	if intentPayload != nil {
		intent = intentPayload.Label
	}

	// We can't make a decision on action without voice (and potentially whatsapp)
	if voice == nil {
		return intent, ""
	}

	// Apply business rules
	switch voice.Outcome {
	case "answered":
		if intent == models.IntentLow {
			return intent, models.ActionRetryWhatsapp
		}
		if intent == models.IntentHigh || intent == models.IntentMedium {
			return intent, models.ActionAssignToSales
		}
		// If intent is not yet known, we can't decide action yet
		return intent, ""

	case "busy":
		return intent, models.ActionRetryWhatsapp

	case "no_answer":
		if whatsapp == nil {
			// Still waiting for WhatsApp signal
			return intent, ""
		}

		if whatsapp.Reply != "" {
			if intent == models.IntentHigh || intent == models.IntentMedium {
				return intent, models.ActionAssignToSales
			}
			if intent == models.IntentLow {
				// They replied but intent is low — nurture via WhatsApp rather than wasting sales rep time
				return intent, models.ActionRetryWhatsapp
			}
			return intent, "" // Need intent to decide
		}

		if whatsapp.Status == "delivered" || whatsapp.Status == "read" {
			return intent, models.ActionRetryWhatsapp
		}

		if whatsapp.Status == "not_delivered" {
			if intent == models.IntentLow {
				return intent, models.ActionMarkUnreachable
			}
			if intent == models.IntentHigh || intent == models.IntentMedium {
				return intent, models.ActionRetryWhatsapp
			}
			return intent, ""
		}
	}

	return intent, ""
}

package service

import (
	"encoding/json"
	"math/rand"
	"time"

	"yuktee-lead-engine/models"

	"github.com/google/uuid"
)

// Simulator handles async signal generation for a lead
type Simulator struct {
	SignalChan chan models.Signal
}

func NewSimulator() *Simulator {
	return &Simulator{
		// Buffered channel to prevent blocking when multiple signals fire closely
		SignalChan: make(chan models.Signal, 10),
	}
}

// Simulate spawns goroutines that generate voice, whatsapp, and intent signals
// with random delays and send them into the shared channel for processing.
func (s *Simulator) Simulate(leadID uuid.UUID) {
	// Voice Agent goroutine: 0-3s delay
	go func() {
		time.Sleep(randomDuration(0, 3000))

		outcomes := []string{"answered", "no_answer", "busy"}
		outcome := outcomes[rand.Intn(len(outcomes))]

		payload, _ := json.Marshal(VoicePayload{Outcome: outcome})
		s.SignalChan <- models.Signal{
			ID:      uuid.New(),
			LeadID:  leadID,
			Source:  models.SourceVoice,
			Payload: payload,
		}
	}()

	// WhatsApp Agent goroutine: 2-5s delay (simulating 45s fallback)
	go func() {
		time.Sleep(randomDuration(2000, 5000))

		statuses := []string{"delivered", "read", "not_delivered"}
		status := statuses[rand.Intn(len(statuses))]
		reply := ""
		if status == "read" && rand.Float32() > 0.5 {
			reply = "Interested in learning more"
		}

		payload, _ := json.Marshal(WhatsappPayload{Status: status, Reply: reply})
		s.SignalChan <- models.Signal{
			ID:      uuid.New(),
			LeadID:  leadID,
			Source:  models.SourceWhatsapp,
			Payload: payload,
		}
	}()

	// Intent Scorer goroutine: 1-4s delay, with possible revision
	go func() {
		time.Sleep(randomDuration(1000, 4000))

		intents := []string{models.IntentHigh, models.IntentMedium, models.IntentLow}
		intentLabel := intents[rand.Intn(len(intents))]

		payload1, _ := json.Marshal(IntentPayload{Label: intentLabel, Revision: 1})
		s.SignalChan <- models.Signal{
			ID:      uuid.New(),
			LeadID:  leadID,
			Source:  models.SourceIntent,
			Payload: payload1,
		}

		// ~60% chance of a revised intent signal
		if rand.Float32() > 0.4 {
			time.Sleep(randomDuration(2000, 4000))
			newIntent := intents[rand.Intn(len(intents))]
			payload2, _ := json.Marshal(IntentPayload{Label: newIntent, Revision: 2})
			s.SignalChan <- models.Signal{
				ID:      uuid.New(),
				LeadID:  leadID,
				Source:  models.SourceIntent,
				Payload: payload2,
			}
		}
	}()
}

func randomDuration(min, max int) time.Duration {
	ms := rand.Intn(max-min+1) + min
	return time.Duration(ms) * time.Millisecond
}

package service

import (
	"context"
	"fmt"
	"log"

	"yuktee-lead-engine/models"
	"yuktee-lead-engine/redis"

	"github.com/google/uuid"
	redisclient "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Processor struct {
	DB    *gorm.DB
	Redis *redisclient.Client
	Sim   *Simulator
}

func NewProcessor(db *gorm.DB, rdb *redisclient.Client, sim *Simulator) *Processor {
	return &Processor{
		DB:    db,
		Redis: rdb,
		Sim:   sim,
	}
}

// Start listens for incoming signals on the simulator's channel
func (p *Processor) Start(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case signal := <-p.Sim.SignalChan:
			p.processSignal(ctx, signal)
		}
	}
}

func (p *Processor) processSignal(ctx context.Context, signal models.Signal) {
	// 1. Redis Lock for Race Condition (Voice vs WhatsApp)
	if signal.Source == models.SourceVoice || signal.Source == models.SourceWhatsapp {
		acquired, err := redis.TryAcquireLock(ctx, p.Redis, signal.LeadID, signal.Source)
		if err != nil {
			log.Printf("Error acquiring redis lock for lead %s: %v\n", signal.LeadID, err)
			return
		}
		if !acquired {
			signal.Superseded = true
		}
	}

	// 2. Transaction: Save signal, re-evaluate, update lead
	err := p.DB.Transaction(func(tx *gorm.DB) error {
		// Save the signal
		if err := tx.Create(&signal).Error; err != nil {
			return err
		}

		// Fetch all signals for this lead (Decide() internally filters superseded ones)
		var signals []models.Signal
		if err := tx.Where("lead_id = ?", signal.LeadID).Find(&signals).Error; err != nil {
			return err
		}

		// Run Decision Engine
		newIntent, newAction := Decide(signals)

		// Fetch current lead state
		var lead models.Lead
		if err := tx.First(&lead, "id = ?", signal.LeadID).Error; err != nil {
			return err
		}

		// Capture current state BEFORE mutation
		var currentIntent, currentAction string
		if lead.Intent != nil {
			currentIntent = *lead.Intent
		}
		if lead.Action != nil {
			currentAction = *lead.Action
		}

		intentChanged := newIntent != "" && newIntent != currentIntent
		actionChanged := newAction != "" && newAction != currentAction

		if !intentChanged && !actionChanged {
			return nil // Nothing changed
		}

		// Update lead fields
		if intentChanged {
			lead.Intent = &newIntent
		}
		if actionChanged {
			lead.Action = &newAction
		}
		if err := tx.Save(&lead).Error; err != nil {
			return err
		}

		// Log state transition when action changes
		if actionChanged {
			var fromAction *string
			if currentAction != "" {
				fromAction = &currentAction
			}
			transition := models.StateTransition{
				ID:         uuid.New(),
				LeadID:     lead.ID,
				FromAction: fromAction,
				ToAction:   &newAction,
				Reason:     fmt.Sprintf("signal from %s", signal.Source),
			}
			if err := tx.Create(&transition).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		log.Printf("Transaction failed for signal %s: %v\n", signal.ID, err)
	}
}

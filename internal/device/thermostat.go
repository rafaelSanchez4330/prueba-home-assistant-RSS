package device

import (
	"sync"
	"time"
)

// Mode representa el modo de operación del termostato
type Mode string

const (
	ModeOff  Mode = "off"
	ModeHeat Mode = "heat"
	ModeCool Mode = "cool"
)

// State representa el estado actual del termostato que se expondrá
type State struct {
	CurrentTemp float64 `json:"current_temp"`
	TargetTemp  float64 `json:"target_temp"`
	Mode        Mode    `json:"mode"`
}

// Thermostat encapsula el estado y la lógica de simulación
type Thermostat struct {
	mu          sync.RWMutex
	currentTemp float64
	targetTemp  float64
	mode        Mode
	
	// Callback opcional cuando el estado cambia
	onStateChanged func()

	// Canal para detener la simulación si es necesario
	stopChan chan struct{}
}

// NewThermostat crea una nueva instancia del termostato
func NewThermostat(initialTemp, initialTarget float64, initialMode Mode) *Thermostat {
	t := &Thermostat{
		currentTemp: initialTemp,
		targetTemp:  initialTarget,
		mode:        initialMode,
		stopChan:    make(chan struct{}),
	}
	return t
}

// SetOnStateChanged define la función a llamar cuando el estado cambia
func (t *Thermostat) SetOnStateChanged(cb func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.onStateChanged = cb
}
// GetState devuelve una copia segura del estado actual
func (t *Thermostat) GetState() State {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return State{
		CurrentTemp: t.currentTemp,
		TargetTemp:  t.targetTemp,
		Mode:        t.mode,
	}
}

// SetTargetTemp actualiza la temperatura objetivo
func (t *Thermostat) SetTargetTemp(temp float64) {
	t.mu.Lock()
	t.targetTemp = temp
	cb := t.onStateChanged
	t.mu.Unlock()
	
	if cb != nil {
		cb()
	}
}

// SetMode actualiza el modo de operación
func (t *Thermostat) SetMode(mode Mode) {
	t.mu.Lock()
	t.mode = mode
	cb := t.onStateChanged
	t.mu.Unlock()
	
	if cb != nil {
		cb()
	}
}

// StartSimulation inicia el bucle de inercia térmica en una gorutina
func (t *Thermostat) StartSimulation() {
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				t.tick()
			case <-t.stopChan:
				return
			}
		}
	}()
}

// StopSimulation detiene el bucle de simulación
func (t *Thermostat) StopSimulation() {
	close(t.stopChan)
}

// tick es la función que simula el calentamiento o enfriamiento
func (t *Thermostat) tick() {
	t.mu.Lock()
	
	// Simulación simple: cambiamos la temperatura en 0.5 grados por tick si es necesario
	delta := 0.5
	changed := false

	switch t.mode {
	case ModeHeat:
		if t.currentTemp < t.targetTemp {
			t.currentTemp += delta
			if t.currentTemp > t.targetTemp {
				t.currentTemp = t.targetTemp
			}
			changed = true
		}
	case ModeCool:
		if t.currentTemp > t.targetTemp {
			t.currentTemp -= delta
			if t.currentTemp < t.targetTemp {
				t.currentTemp = t.targetTemp
			}
			changed = true
		}
	case ModeOff:
		// Opcional: simular inercia a temperatura ambiente
	}

	// Guardamos el callback localmente para no retener el lock al llamarlo
	cb := t.onStateChanged
	t.mu.Unlock()

	// Si hubo un cambio y hay un callback, lo llamamos
	if changed && cb != nil {
		cb()
	}
}

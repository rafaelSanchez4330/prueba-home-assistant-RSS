package mqtt

import (
	"log"
	"strconv"

	paho "github.com/eclipse/paho.mqtt.golang"
	"thermostat/internal/device"
)

// SetupSubscriptions registra los listeners para los comandos
func (c *Client) SetupSubscriptions() {
	c.client.Subscribe("thermostat_sim/cmd/temp_set", 1, c.handleTempSet)
	c.client.Subscribe("thermostat_sim/cmd/mode_set", 1, c.handleModeSet)
	log.Println("Suscripciones MQTT configuradas.")
}

// handleTempSet se ejecuta cuando HA pide cambiar la temperatura objetivo
func (c *Client) handleTempSet(client paho.Client, msg paho.Message) {
	payload := string(msg.Payload())
	log.Printf("MQTT: Comando recibido - Cambiar temperatura a %s\n", payload)
	
	if target, err := strconv.ParseFloat(payload, 64); err == nil {
		c.therm.SetTargetTemp(target)
		c.PublishState()
	}
}

// handleModeSet se ejecuta cuando HA pide cambiar de off/heat/cool
func (c *Client) handleModeSet(client paho.Client, msg paho.Message) {
	mode := string(msg.Payload())
	log.Printf("MQTT: Comando recibido - Cambiar modo a %s\n", mode)
	
	c.therm.SetMode(device.Mode(mode))
	c.PublishState()
}

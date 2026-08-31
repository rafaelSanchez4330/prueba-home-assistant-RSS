package mqtt

import (
	"encoding/json"
	"log"
)

// PublishDiscovery envía la configuración a Home Assistant para Auto-Discovery
func (c *Client) PublishDiscovery() {
	topic := "homeassistant/climate/thermostat_sim/config"
	
	config := map[string]interface{}{
		"name": "Termostato Simulado",
		"unique_id": "thermostat_sim_001",
		
		"temperature_state_topic": "thermostat_sim/state",
		"temperature_state_template": "{{ value_json.current_temp }}", // Map to JSON key from device.State
		
		"mode_state_topic": "thermostat_sim/state",
		"mode_state_template": "{{ value_json.mode }}",
		
		"temperature_command_topic": "thermostat_sim/cmd/temp_set",
		"mode_command_topic": "thermostat_sim/cmd/mode_set",
		
		"modes": []string{"off", "heat", "cool"},
		"min_temp": 10.0,
		"max_temp": 35.0,
		"temp_step": 0.5,
		
		"device": map[string]interface{}{
			"identifiers": []string{"thermostat_sim_001"},
			"name": "Simulador IoT Go",
			"manufacturer": "Prueba Técnica",
			"model": "V1",
		},
	}

	payload, _ := json.Marshal(config)
	
	// Retained=true para que HA lo lea siempre al arrancar
	token := c.client.Publish(topic, 1, true, payload)
	token.Wait()
	log.Println("Mensaje de Auto-Discovery enviado a Home Assistant")
}

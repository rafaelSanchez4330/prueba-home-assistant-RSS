package mqtt

import (
	"encoding/json"
	"log"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
	"thermostat/internal/device"
)

// Client envuelve la conexión MQTT
type Client struct {
	client paho.Client
	therm  *device.Thermostat
}

// NewClient inicializa y conecta el cliente MQTT
func NewClient(brokerURL string, clientID string, therm *device.Thermostat) (*Client, error) {
	opts := paho.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(clientID)
	
	// Configuramos reconexión automática (vital en IoT)
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(10 * time.Second)

	opts.OnConnect = func(c paho.Client) {
		log.Println("Conectado al broker MQTT exitosamente")
	}

	opts.OnConnectionLost = func(c paho.Client, err error) {
		log.Printf("Conexión MQTT perdida: %v\n", err)
	}

	c := paho.NewClient(opts)
	if token := c.Connect(); token.Wait() && token.Error() != nil {
		return nil, token.Error()
	}

	return &Client{
		client: c,
		therm:  therm,
	}, nil
}

// PublishState envía el estado actual del termostato en formato JSON
func (c *Client) PublishState() {
	topic := "thermostat_sim/state"
	state := c.therm.GetState() // Get thread-safe copy of state
	
	payload, err := json.Marshal(state)
	if err != nil {
		log.Printf("Error serializando el estado: %v", err)
		return
	}
	
	// Publicamos con QoS 0
	c.client.Publish(topic, 0, false, payload)
}

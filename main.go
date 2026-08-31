package main

import (
	"log"
	"net/http"
	"os"
	
	"thermostat/internal/api"
	"thermostat/internal/device"
	"thermostat/internal/mqtt"
)

func main() {
	// 1. Inicializar el dispositivo (termostato)
	// Empezamos con 20.0C actuales, 22.0C objetivo, en modo calor
	therm := device.NewThermostat(20.0, 22.0, device.ModeHeat)
	
	// Iniciar la simulación de inercia térmica
	therm.StartSimulation()
	defer therm.StopSimulation()
	
	// 2. Configurar el multiplexor y la API HTTP
	mux := http.NewServeMux()
	apiHandler := api.NewAPI(therm)
	apiHandler.RegisterRoutes(mux)
	
	// 3. Servir archivos estáticos del frontend
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/", fs)
	
	// 4. Inicializar conexión MQTT
	broker := os.Getenv("MQTT_BROKER")
	if broker == "" {
		broker = "tcp://localhost:1883"
	}
	clientID := os.Getenv("MQTT_CLIENT_ID")
	if clientID == "" {
		clientID = "thermostat_sim_local"
	}

	mqttClient, err := mqtt.NewClient(broker, clientID, therm)
	if err != nil {
		log.Printf("Advertencia: No se pudo conectar al broker MQTT: %v", err)
	} else {
		mqttClient.PublishDiscovery()
		mqttClient.SetupSubscriptions()
		
		// Cuando el estado cambie, publicamos en MQTT
		therm.SetOnStateChanged(func() {
			mqttClient.PublishState()
		})
	}

	log.Println("Simulador de Termostato iniciado.")
	log.Println("Frontend web disponible en: http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

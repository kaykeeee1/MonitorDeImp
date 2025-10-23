package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"bytes"
	"time"

	"github.com/gosnmp/gosnmp"
)

// Estrutura do dado que será enviado ao backend
type PrinterData struct {
	IP          string  `json:"ip"`
	Status      string  `json:"status"`
	PagesCount  int     `json:"pages_count"`
	TonerLevel  int     `json:"toner_level"`
	Timestamp   string  `json:"timestamp"`
}

func main() {
	printerIP := "192.168.0.50" // IP da impressora
	community := "public"       // SNMP community
	backendURL := "http://localhost:3000/api/impressoras" // URL do backend

	g := &gosnmp.GoSNMP{
		Target:    printerIP,
		Port:      161,
		Community: community,
		Version:   gosnmp.Version2c,
		Timeout:   time.Duration(2) * time.Second,
		Retries:   2,
	}
	err := g.Connect()
	if err != nil {
		log.Fatalf("Erro ao conectar à impressora: %v", err)
	}
	defer g.Conn.Close()

	// OIDs padrão do Printer-MIB (muitos modelos suportam)
	oids := []string{
		"1.3.6.1.2.1.43.10.2.1.4.1.1", // Total de páginas impressas
		"1.3.6.1.2.1.43.11.1.1.9.1.1", // Nível de toner (0–100 ou -3/-2 = vazio)
		"1.3.6.1.2.1.25.3.5.1.1.1",    // Status (1=unknown, 2=running, 3=warning, 4=testing, 5=down)
	}

	result, err := g.Get(oids)
	if err != nil {
		log.Fatalf("Erro ao buscar dados SNMP: %v", err)
	}

	var pages, toner int
	var statusText string

	for _, variable := range result.Variables {
		switch variable.Name {
		case oids[0]:
			if value, ok := variable.Value.(int); ok {
				pages = value
			}
		case oids[1]:
			if value, ok := variable.Value.(int); ok {
				toner = value
			}
		case oids[2]:
			if value, ok := variable.Value.(int); ok {
				switch value {
				case 2:
					statusText = "operacional"
				case 3:
					statusText = "atenção"
				case 5:
					statusText = "offline"
				default:
					statusText = "desconhecido"
				}
			}
		}
	}

	data := PrinterData{
		IP:         printerIP,
		Status:     statusText,
		PagesCount: pages,
		TonerLevel: toner,
		Timestamp:  time.Now().Format(time.RFC3339),
	}

	jsonData, _ := json.Marshal(data)
	fmt.Println("Dados coletados:", string(jsonData))

	// Enviar para backend
	resp, err := http.Post(backendURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Erro ao enviar dados ao backend: %v", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("Resposta do servidor: %s\n", resp.Status)
}

// Copia este ficheiro para config.h e ajusta os valores.
#pragma once

// WiFi de casa (modo STA). Deixa vazio para arrancar só em SoftAP "Ph5ve".
#define WIFI_SSID ""
#define WIFI_PASSWORD ""

// Modo AP de emergência (usado quando não há WiFi configurado ou a ligação falha).
#define AP_SSID "Ph5ve"
#define AP_PASSWORD "ph5ve" // minimo 8 caracteres

// IP do aparelho que corre o Ph5ve (PC/telemóvel). Para lá é desviado
// manuals.playstation.net (o Guia do Utilizador da PS5).
// Ex.: "192.168.1.50". Vazio = usa o proprio IP do ESP32 (so para testes).
#define HIJACK_IP ""

// DNS upstream para os restantes nomes (o router ou um publico).
#define UPSTREAM_DNS "9.9.9.9"

// Tempo maximo a esperar pelo upstream (ms).
#define UPSTREAM_TIMEOUT_MS 1500

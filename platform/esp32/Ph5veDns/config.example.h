// Copy this file to config.h and adjust the values.
#pragma once

// Home WiFi (STA mode). Leave empty to start only as the "Ph5ve" SoftAP.
#define WIFI_SSID ""
#define WIFI_PASSWORD ""

// Emergency AP mode (used when no WiFi is configured or the connection fails).
#define AP_SSID "Ph5ve"
#define AP_PASSWORD "ph5vehive" // at least 8 characters

// IP of the device running Ph5ve (PC/phone). It receives the traffic for
// manuals.playstation.net (the PS5 User's Guide).
// E.g. "192.168.1.50". Empty = use the ESP32's own IP (for tests only).
#define HIJACK_IP ""

// Upstream DNS for all other names (the router or a public one).
#define UPSTREAM_DNS "9.9.9.9"

// Maximum time to wait for the upstream (ms).
#define UPSTREAM_TIMEOUT_MS 1500

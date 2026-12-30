/*
 * Ph5ve DNS (ESP32 / ESP32-S3 / ESP8266 with Ethernet or WiFi)
 * -----------------------------------------------------------------
 * DNS box for the PS5 network:
 *   - redirects manuals.playstation.net to the IP of the device running
 *     Ph5ve (the jailbreak opens in the PS5 User's Guide);
 *   - blocks the update download servers (NXDOMAIN);
 *   - forwards everything else to UPSTREAM_DNS (the PS5 keeps internet).
 *
 * This is the "always-on firewall" part of the idea: the ESP32 stays plugged
 * in and the update protection works even with the PC turned off.
 *
 * HONEST NOTE: this sketch has not been tested on hardware in this repository.
 * It builds with Arduino IDE (ESP32 boards) or PlatformIO (platformio.ini).
 * It does NOT serve HTTPS or the jailbreak page - for that, run the Ph5ve
 * core on a PC/phone and point HIJACK_IP to it.
 */

#include <WiFi.h>
#include <WiFiUdp.h>
#include <string.h>

#if __has_include("config.h")
#include "config.h"
#else
#error "Copy config.example.h to config.h and adjust the values."
#endif

// Domains redirected to HIJACK_IP (the User's Guide).
static const char *kHijack[] = {
  "manuals.playstation.net",
};

// PS5 + PS4 update download servers (same list as the core).
static const char *kBlock[] = {
  "dau01.ps5.update.playstation.net", "dbr01.ps5.update.playstation.net",
  "dcn01.ps5.update.playstation.net", "deu01.ps5.update.playstation.net",
  "dhk01.ps5.update.playstation.net", "djp01.ps5.update.playstation.net",
  "dkr01.ps5.update.playstation.net", "dmx01.ps5.update.playstation.net",
  "dru01.ps5.update.playstation.net", "dsa01.ps5.update.playstation.net",
  "dtw01.ps5.update.playstation.net", "duk01.ps5.update.playstation.net",
  "dus01.ps5.update.playstation.net",
  "dau01.ps4.update.playstation.net", "dbr01.ps4.update.playstation.net",
  "dcn01.ps4.update.playstation.net", "deu01.ps4.update.playstation.net",
  "dhk01.ps4.update.playstation.net", "djp01.ps4.update.playstation.net",
  "dkr01.ps4.update.playstation.net", "dmx01.ps4.update.playstation.net",
  "dru01.ps4.update.playstation.net", "dsa01.ps4.update.playstation.net",
  "dtw01.ps4.update.playstation.net", "duk01.ps4.update.playstation.net",
  "dus01.ps4.update.playstation.net",
  "update.playstation.net.edgesuite.net",
  "update.playstation.org.edgesuite.net",
};

static const uint16_t kDnsPort = 53;
static const int kMaxLabels = 16;

WiFiUDP dnsUdp;
WiFiUDP upstreamUdp;
IPAddress hijackIp;
IPAddress upstreamIp;

uint32_t statQueries = 0, statHijack = 0, statBlocked = 0, statForwarded = 0, statErrors = 0;
uint32_t lastStatsMs = 0;

// Reads a DNS name (no compression in the question) and returns the offset after it.
static int readName(const uint8_t *buf, int len, int off, char *out, size_t outLen) {
  int pos = off;
  size_t w = 0;
  int total = 0;
  while (pos < len) {
    uint8_t l = buf[pos++];
    if (l == 0) break;
    if (l & 0xC0) return -1;           // pointer in the question: not supported here
    if (pos + l > len) return -1;
    if (total > 0 && w + 1 < outLen) out[w++] = '.';
    for (int i = 0; i < l && w + 1 < outLen; i++) {
      char c = (char)buf[pos + i];
      if (c >= 'A' && c <= 'Z') c = c - 'A' + 'a';
      out[w++] = c;
    }
    total += l + 1;
    pos += l;
    if (total > 253) return -1;
  }
  out[w] = 0;
  return pos;
}

static bool domainMatches(const char *host, const char *rule) {
  // the rule "example.com" blocks example.com and *.example.com
  size_t hl = strlen(host), rl = strlen(rule);
  if (hl == rl) return strcmp(host, rule) == 0;
  if (hl > rl && host[hl - rl - 1] == '.') return strcmp(host + hl - rl, rule) == 0;
  return false;
}

static bool inList(const char *const *list, size_t n, const char *host) {
  for (size_t i = 0; i < n; i++) {
    if (domainMatches(host, list[i])) return true;
  }
  return false;
}

static bool exactInList(const char *const *list, size_t n, const char *host) {
  for (size_t i = 0; i < n; i++) {
    if (strcmp(host, list[i]) == 0) return true;
  }
  return false;
}

// Builds a local response. answers: 0 = no answers (NOERROR), 1 = A hijack.
static int buildLocalResponse(const uint8_t *q, int qLen, int qEnd, uint8_t rcode,
                              bool answerHijack, uint8_t *out) {
  if (qEnd + 0 > qLen || qLen < 12) return 0;
  memcpy(out, q, qEnd);
  out[2] = 0x81;                         // QR=1, RD copied?
  out[2] = (q[2] & 0x01) | 0x80;
  out[3] = 0x80 | (rcode & 0x0F);        // RA=1, rcode
  uint16_t an = answerHijack ? 1 : 0;
  out[6] = an >> 8; out[7] = an & 0xFF;  // ANCOUNT
  out[8] = 0; out[9] = 0; out[10] = 0; out[11] = 0;
  int pos = qEnd;
  if (answerHijack) {
    out[pos++] = 0xC0; out[pos++] = 0x0C;            // name = question
    out[pos++] = 0x00; out[pos++] = 0x01;            // type A
    out[pos++] = 0x00; out[pos++] = 0x01;            // class IN
    out[pos++] = 0; out[pos++] = 0; out[pos++] = 0; out[pos++] = 60;  // TTL 60 s
    out[pos++] = 0x00; out[pos++] = 0x04;
    out[pos++] = hijackIp[0]; out[pos++] = hijackIp[1];
    out[pos++] = hijackIp[2]; out[pos++] = hijackIp[3];
  }
  return pos;
}

static void handlePacket(const uint8_t *pkt, int len, IPAddress clientIp, uint16_t clientPort) {
  if (len < 12 || (pkt[2] & 0x80)) return;              // not a question
  uint16_t qd = (pkt[4] << 8) | pkt[5];
  if (qd != 1) return;
  char host[256];
  int qEnd = readName(pkt, len, 12, host, sizeof(host));
  if (qEnd < 0 || qEnd + 4 > len) return;
  uint16_t qtype = (pkt[qEnd] << 8) | pkt[qEnd + 1];
  qEnd += 4;

  statQueries++;
  uint8_t out[512];

  if (exactInList(kHijack, sizeof(kHijack) / sizeof(kHijack[0]), host)) {
    statHijack++;
    bool answerA = (qtype == 1 || qtype == 255);
    int n = buildLocalResponse(pkt, len, qEnd, 0, answerA, out);
    dnsUdp.beginPacket(clientIp, clientPort);
    dnsUdp.write(out, n);
    dnsUdp.endPacket();
    return;
  }
  if (inList(kBlock, sizeof(kBlock) / sizeof(kBlock[0]), host)) {
    statBlocked++;
    int n = buildLocalResponse(pkt, len, qEnd, 3 /* NXDOMAIN */, false, out);
    dnsUdp.beginPacket(clientIp, clientPort);
    dnsUdp.write(out, n);
    dnsUdp.endPacket();
    return;
  }

  // Forward to the upstream and wait for the answer.
  if (upstreamUdp.beginPacket(upstreamIp, 53) == 0) { statErrors++; return; }
  upstreamUdp.write(pkt, len);
  upstreamUdp.endPacket();
  uint32_t start = millis();
  while ((uint32_t)(millis() - start) < UPSTREAM_TIMEOUT_MS) {
    int sz = upstreamUdp.parsePacket();
    if (sz > 0) {
      uint8_t resp[512];
      int rn = upstreamUdp.read(resp, sizeof(resp));
      if (rn > 0) {
        statForwarded++;
        if (rn >= 2) { resp[0] = pkt[0]; resp[1] = pkt[1]; }  // restore the ID
        dnsUdp.beginPacket(clientIp, clientPort);
        dnsUdp.write(resp, rn);
        dnsUdp.endPacket();
        return;
      }
    }
    delay(2);
  }
  statErrors++;
  int n = buildLocalResponse(pkt, len, qEnd, 2 /* SERVFAIL */, false, out);
  dnsUdp.beginPacket(clientIp, clientPort);
  dnsUdp.write(out, n);
  dnsUdp.endPacket();
}

void setup() {
  Serial.begin(115200);
  delay(200);
  Serial.println();
  Serial.println("Ph5ve DNS (ESP32)");

  hijackIp = IPAddress(0, 0, 0, 0);
  if (strlen(HIJACK_IP) > 0) {
    hijackIp.fromString(HIJACK_IP);
  }
  upstreamIp.fromString(UPSTREAM_DNS);
  if (upstreamIp == IPAddress(0, 0, 0, 0)) upstreamIp = IPAddress(9, 9, 9, 9);

  bool haveWifi = strlen(WIFI_SSID) > 0;
  if (haveWifi) {
    WiFi.mode(WIFI_STA);
    WiFi.begin(WIFI_SSID, WIFI_PASSWORD);
    Serial.print("WiFi ");
    for (int i = 0; i < 60 && WiFi.status() != WL_CONNECTED; i++) {
      delay(250);
      Serial.print('.');
    }
    Serial.println();
  }
  if (!haveWifi || WiFi.status() != WL_CONNECTED) {
    WiFi.mode(WIFI_AP);
    WiFi.softAP(AP_SSID, AP_PASSWORD);
    Serial.print("AP ");
    Serial.print(AP_SSID);
    Serial.print(" IP ");
    Serial.println(WiFi.softAPIP());
  } else {
    Serial.print("IP ");
    Serial.println(WiFi.localIP());
  }

  if (hijackIp == IPAddress(0, 0, 0, 0)) {
    hijackIp = (WiFi.getMode() == WIFI_AP) ? WiFi.softAPIP() : WiFi.localIP();
    Serial.print("HIJACK_IP is empty: using own IP ");
    Serial.println(hijackIp);
  }
  Serial.print("manuals.playstation.net -> ");
  Serial.println(hijackIp);
  Serial.print("Upstream DNS: ");
  Serial.println(upstreamIp);

  dnsUdp.begin(kDnsPort);
  upstreamUdp.begin(0);  // ephemeral port for the upstream answers
  Serial.println("DNS listening on port 53");
}

void loop() {
  int sz = dnsUdp.parsePacket();
  if (sz > 0) {
    uint8_t pkt[512];
    int n = dnsUdp.read(pkt, sizeof(pkt));
    if (n > 0) handlePacket(pkt, n, dnsUdp.remoteIP(), dnsUdp.remotePort());
  }
  if (millis() - lastStatsMs > 10000) {
    lastStatsMs = millis();
    Serial.printf("DNS: q=%lu hijack=%lu blocked=%lu fwd=%lu err=%lu\n",
                  (unsigned long)statQueries, (unsigned long)statHijack,
                  (unsigned long)statBlocked, (unsigned long)statForwarded,
                  (unsigned long)statErrors);
  }
}

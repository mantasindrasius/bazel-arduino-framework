#include <Arduino.h>
#include <PubSubClient.h>
#include <ESP8266WiFi.h>

static WiFiClient wifi_client;
static PubSubClient mqtt(wifi_client);

void setup() {
  Serial.begin(115200);
  WiFi.mode(WIFI_STA);
  WiFi.begin("example-ssid", "example-password");
  mqtt.setServer("broker.example", 1883);
}

void loop() {
  if (WiFi.status() == WL_CONNECTED && (mqtt.connected() || mqtt.connect("esp8266"))) {
    mqtt.publish("esp8266/uptime", String(millis()).c_str());
    mqtt.loop();
  }
  delay(1000);
}

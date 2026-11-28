// LoRa beacon for a TTGO LoRa32-style ESP32 board with an SX1276 (868 MHz).
#include <Arduino.h>
#include <RadioLib.h>

// NSS 18, DIO0 26, RESET 14, DIO1 33 — the TTGO LoRa32 V1/V2 wiring.
static SX1276 radio = new Module(18, 26, 14, 33);
static uint32_t count = 0;

void setup() {
  Serial.begin(115200);
  ConfigLoRa_t config;
  config.frequency = RADIOLIB_UNIT_MEGA(868);
  const int16_t state = radio.begin(config);
  Serial.printf("[SX1276] begin: %d\n", state);
}

void loop() {
  String packet = "lora #" + String(count++);
  const int16_t state = radio.transmit(packet);
  Serial.printf("[SX1276] transmit '%s': %d\n", packet.c_str(), state);
  delay(5000);
}

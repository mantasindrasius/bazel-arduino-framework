// The Adafruit nRF52 sketch: prints a line on Serial1 (UARTE0, pins 0/1 on the Feather), then blinks.
#include <Arduino.h>

void setup() {
  Serial1.begin(115200);
  Serial1.println("arduino_nrf52: hello from Feather nRF52840");
  pinMode(LED_BUILTIN, OUTPUT);
}

void loop() {
  digitalToggle(LED_BUILTIN);
  delay(500);
}

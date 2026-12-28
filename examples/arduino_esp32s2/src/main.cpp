#include <Arduino.h>

void setup() {
  Serial.begin(115200);
}

void loop() {
  Serial.println("esp32s2 alive");
  delay(1000);
}

// An Arduino IDE sketch in two tabs, built from its .ino files as the IDE builds it:
// setup() calls report(), defined below it, and loop() calls blink_once() from blink.ino.
// Neither call compiles without the prototypes the sketch conversion generates.

void setup() {
  Serial.begin(115200);
  report();
  pinMode(LED_BUILTIN, OUTPUT);
}

void loop() {
  blink_once();
}

void report() {
  Serial.println("arduino_stm32: hello from an .ino sketch");
}

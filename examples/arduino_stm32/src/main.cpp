// The STM32duino sketch: prints a line on Serial (USART2 on the Nucleo-F411RE), then blinks.
#include <Arduino.h>

// The board's SystemClock_Config (weak, in the variant) starts the 8 MHz HSE-BYPASS and
// the PLL for 100 MHz. This sketch ships it unmodified: the firmware runs the board's
// real clock config — on hardware, and on Renode, whose stm32f412 machine models the
// STM32F4 RCC and brings the clock tree up. Only QEMU's netduinoplus2 machine has no
// RCC model (its registers read 0, so HSERDY never sets); the QEMU test's binary links
// src/qemu_clock_override.cpp, which overrides this weak symbol with a no-op and keeps
// the firmware on the reset clock (HSI 16 MHz, the SYSCLK the CMSIS reset value
// reports) — exactly like the native stm32_cube example does there.

void setup() {
  Serial.begin(115200);
  Serial.println("arduino_stm32: hello from Nucleo-F411RE");
  pinMode(LED_BUILTIN, OUTPUT);
}

void loop() {
  digitalWrite(LED_BUILTIN, !digitalRead(LED_BUILTIN));
  delay(500);
}

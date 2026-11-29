// The QEMU-only clock override: compiled into the QEMU test's binary only.
//
// QEMU's netduinoplus2 (STM32F405) machine has no RCC model — its RCC registers read
// 0, so the board's SystemClock_Config (weak, in the variant) would wait forever on
// HSERDY. Overriding it with a no-op keeps the firmware on the reset clock (HSI
// 16 MHz): the USART prescalers read RCC's reset state and Serial.begin computes its
// divider from that, so the UART line comes out. The shipped sketch (src/main.cpp)
// and the Renode test, whose stm32f412 machine models the RCC, run the board's real
// clock config.
#include <stdint.h>

extern "C" void SystemClock_Config(void) {}

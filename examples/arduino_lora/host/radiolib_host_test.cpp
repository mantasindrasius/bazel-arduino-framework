// RadioLib, from the same archive the ESP32 sketch links, built for the host toolchain and
// run against an emulated SX1276 (fake_sx127x_hal.h). Exit 0 = every check passed.
#include <RadioLib.h>

#include <cstdio>
#include <cstring>

#include "fake_sx127x_hal.h"

static int failures = 0;

static void check(bool ok, const char* what) {
  std::printf("%s: %s\n", ok ? "ok" : "FAIL", what);
  if (!ok) failures++;
}

int main() {
  FakeSx127xHal hal;
  Module module(&hal, /*cs=*/18, /*irq=*/26, /*rst=*/14, /*gpio=*/33);  // TTGO LoRa32 pins
  SX1276 radio(&module);

  ConfigLoRa_t config;  // 868 MHz, BW 125 kHz, SF9, CR 4/7, preamble 8, explicit header, CRC on
  config.frequency = RADIOLIB_UNIT_MEGA(868);
  check(radio.begin(config) == RADIOLIB_ERR_NONE, "begin() finds an SX1276 (RegVersion 0x12)");

  // SX1276 datasheet 4.1.1.7: Tsym = 2^SF / BW = 4.096 ms; Tpreamble = (8 + 4.25) Tsym;
  // payload symbols = 8 + ceil((8*10 - 4*9 + 28 + 16) / (4*9)) * (3 + 4) = 29
  // => (12.25 + 29) * 4.096 ms = 168.96 ms for a 10-byte payload.
  const RadioLibTime_t time_on_air = radio.getTimeOnAir(10);
  std::printf("time on air (10 bytes): %lu us\n", static_cast<unsigned long>(time_on_air));
  check(time_on_air == 168960, "time on air of 10 bytes at SF9/BW125/CR4-7 is 168960 us");

  const char payload[] = "hello lora";
  hal.fifo_writes.clear();
  const int16_t state = radio.transmit(reinterpret_cast<const uint8_t*>(payload), std::strlen(payload));
  check(state == RADIOLIB_ERR_NONE, "transmit() completes (DIO0 TxDone)");
  check(hal.fifo_writes.size() == std::strlen(payload) &&
            std::memcmp(hal.fifo_writes.data(), payload, std::strlen(payload)) == 0,
        "transmit() writes exactly the payload bytes to the FIFO");

  return failures == 0 ? 0 : 1;
}

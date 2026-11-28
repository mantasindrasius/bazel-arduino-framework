// A RadioLibHal with no hardware behind it: an emulated SX127x register file on the SPI bus.
//
// SX127x SPI framing (datasheet 4.3): the first byte is the address, bit 7 set for a write;
// the following bytes are data, with auto-increment for every register except the FIFO
// (0x00). Reads of RegVersion (0x42) return 0x12, the SX1276/77/78/79 silicon version.
// Every byte written to the FIFO is kept, so a test can see the packet RadioLib sends.
// DIO0 always reads high, so "TxDone" is signalled as soon as RadioLib waits for it.
#pragma once

#include <RadioLib.h>

#include <cstdint>
#include <cstring>
#include <vector>

class FakeSx127xHal : public RadioLibHal {
 public:
  static constexpr uint32_t kInput = 0, kOutput = 1, kLow = 0, kHigh = 1, kRising = 1, kFalling = 2;

  FakeSx127xHal() : RadioLibHal(kInput, kOutput, kLow, kHigh, kRising, kFalling) {
    std::memset(registers_, 0, sizeof(registers_));
    registers_[0x42] = 0x12;  // RegVersion
  }

  std::vector<uint8_t> fifo_writes;

  void pinMode(uint32_t, uint32_t) override {}
  void digitalWrite(uint32_t, uint32_t) override {}
  uint32_t digitalRead(uint32_t) override { return kHigh; }
  void attachInterrupt(uint32_t, void (*)(void), uint32_t) override {}
  void detachInterrupt(uint32_t) override {}
  void delay(RadioLibTime_t ms) override { now_us_ += ms * 1000; }
  void delayMicroseconds(RadioLibTime_t us) override { now_us_ += us; }
  RadioLibTime_t millis() override { return (now_us_ += 1000) / 1000; }
  RadioLibTime_t micros() override { return now_us_ += 1; }
  long pulseIn(uint32_t, uint32_t, RadioLibTime_t) override { return 0; }
  int16_t spiBegin() override { return RADIOLIB_ERR_NONE; }
  void spiBeginTransaction() override {}
  void spiEndTransaction() override {}
  int16_t spiEnd() override { return RADIOLIB_ERR_NONE; }

  int16_t spiTransfer(uint8_t* out, size_t len, uint8_t* in) override {
    if (len == 0) return RADIOLIB_ERR_NONE;
    const bool write = out[0] & 0x80;
    uint8_t address = out[0] & 0x7F;
    if (in) in[0] = 0;
    for (size_t i = 1; i < len; i++) {
      if (write) {
        if (address == 0x00) fifo_writes.push_back(out[i]);
        registers_[address] = out[i];
      } else if (in) {
        in[i] = registers_[address];
      }
      if (address != 0x00) address = (address + 1) & 0x7F;
    }
    return RADIOLIB_ERR_NONE;
  }

 private:
  uint8_t registers_[128];
  RadioLibTime_t now_us_ = 0;
};

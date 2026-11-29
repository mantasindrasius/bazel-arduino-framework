/* The variant linker script of the fixture core. */
MEMORY
{
  FLASH (rx) : ORIGIN = 0x8000000, LENGTH = 512K
  RAM (rwx) : ORIGIN = 0x20000000, LENGTH = 128K
}

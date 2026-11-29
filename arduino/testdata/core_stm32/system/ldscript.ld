/* The system linker script of the fixture core (extends the default script with INSERT). */
SECTIONS
{
  .noinit (NOLOAD) :
  {
    *(.noinit)
  }
} INSERT AFTER .bss;

// Distributed Acoustic Telescope — edge node firmware scaffold (Rust)
// On-device detection only. No continuous audio egress.

#![no_std]
#![no_main]

use core::panic::PanicInfo;

mod dsp;
mod classifier;
mod event;

#[panic_handler]
fn panic(_info: &PanicInfo) -> ! {
    loop {}
}

#[no_mangle]
pub extern "C" fn main() -> ! {
    // Future: init ADC / I2S / geophone front-end, RTC, radio.
    // Loop: sample → features → classify → emit metadata event notice if confident.
    loop {
        // Placeholder
    }
}

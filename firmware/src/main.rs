// Distributed Acoustic Telescope — edge node firmware scaffold
// On-device detection only. No continuous audio egress.

#![no_std]
#![no_main]

use core::panic::PanicInfo;

mod classifier;
mod dsp;
mod event;
mod pipeline;
mod timing;

use pipeline::NodePipeline;

#[panic_handler]
fn panic(_info: &PanicInfo) -> ! {
    loop {}
}

#[no_mangle]
pub extern "C" fn main() -> ! {
    let mut pipe = NodePipeline::new(1);
    let mut window = [0i16; 512];

    loop {
        // Real system: fill window from ADC/I2S/geophone DMA, then:
        pipe.timebase.tick(10); // structural tick
        let _notice = pipe.process_window(&window);
        // if let Some(n) = _notice { radio_send_metadata(&n); }
        window.fill(0); // never retain raw samples
    }
}

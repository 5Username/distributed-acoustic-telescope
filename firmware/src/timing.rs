// Local timing model for EventNotice generation.
// Supports monotonic counter + optional external sync offset.
// No claim of absolute time accuracy.

#[derive(Clone, Copy, Debug, Default)]
pub struct Timebase {
    /// Monotonic milliseconds since boot (or synthetic)
    pub monotonic_ms: u64,
    /// Offset applied when a sync pulse / PNT reference is available
    pub sync_offset_ms: i64,
    pub synced: bool,
}

impl Timebase {
    pub fn now_ms(&self) -> u64 {
        if self.synced {
            (self.monotonic_ms as i64 + self.sync_offset_ms).max(0) as u64
        } else {
            self.monotonic_ms
        }
    }

    pub fn tick(&mut self, delta_ms: u64) {
        self.monotonic_ms = self.monotonic_ms.saturating_add(delta_ms);
    }

    pub fn apply_sync(&mut self, reference_ms: u64) {
        self.sync_offset_ms = reference_ms as i64 - self.monotonic_ms as i64;
        self.synced = true;
    }
}

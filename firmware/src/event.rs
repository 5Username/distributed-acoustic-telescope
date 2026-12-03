// Compact event notice — the only thing that should leave the node toward the mesh.

use crate::classifier::EventClass;
use heapless::Vec;

pub struct EventNotice {
    pub node_id: u32,
    pub timestamp_ms: u64, // local or synchronized timebase
    pub class: EventClass,
    pub confidence: f32,
    pub features: Vec<f32, 8>,
}

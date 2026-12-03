// Compact event notice — only structure that should leave the node toward the mesh.

use crate::classifier::EventClass;
use crate::dsp::FeatureVector;
use heapless::Vec;

#[derive(Clone, Debug)]
pub struct EventNotice {
    pub node_id: u32,
    pub timestamp_ms: u64,
    pub synced: bool,
    pub class: EventClass,
    pub confidence: f32,
    pub features: Vec<f32, 8>,
}

impl EventNotice {
    pub fn from_classification(
        node_id: u32,
        timestamp_ms: u64,
        synced: bool,
        class: EventClass,
        confidence: f32,
        fv: &FeatureVector,
    ) -> Self {
        let mut features = Vec::new();
        let _ = features.push(fv.onset_strength);
        let _ = features.push(fv.energy);
        let _ = features.push(fv.bandwidth_proxy);
        let _ = features.push(fv.duration_ms);
        let _ = features.push(fv.ground_coupled_ratio);
        EventNotice {
            node_id,
            timestamp_ms,
            synced,
            class,
            confidence,
            features,
        }
    }
}

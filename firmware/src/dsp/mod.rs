// Non-semantic feature extraction for impulsive, vehicle, wildlife, and ground-coupled events.

#[derive(Clone, Copy, Debug, Default)]
pub struct FeatureVector {
    pub onset_strength: f32,
    pub energy: f32,
    pub bandwidth_proxy: f32,
    pub duration_ms: f32,
    pub ground_coupled_ratio: f32, // for buried nodes; 0 for air-only
}

pub fn extract(_samples: &[i16]) -> FeatureVector {
    FeatureVector::default()
}

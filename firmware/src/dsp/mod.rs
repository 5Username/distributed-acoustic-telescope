#[derive(Clone, Copy, Debug, Default)]
pub struct FeatureVector {
    pub onset_strength: f32,
    pub energy: f32,
    pub bandwidth_proxy: f32,
    pub duration_ms: f32,
    pub ground_coupled_ratio: f32,
}

pub fn extract(samples: &[i16]) -> FeatureVector {
    if samples.is_empty() {
        return FeatureVector::default();
    }
    let mut sum_sq: f64 = 0.0;
    let mut max_abs: i32 = 0;
    for &s in samples {
        let a = (s as i32).abs();
        if a > max_abs {
            max_abs = a;
        }
        sum_sq += (s as f64) * (s as f64);
    }
    let energy = (sum_sq / samples.len() as f64) as f32;
    let onset = if energy > 1e-6 {
        (max_abs as f32) / (energy.sqrt() + 1e-6)
    } else {
        0.0
    };
    FeatureVector {
        onset_strength: onset.min(20.0) / 20.0,
        energy,
        bandwidth_proxy: 0.0, // placeholder for spectral measure
        duration_ms: 0.0,
        ground_coupled_ratio: 0.0,
    }
}

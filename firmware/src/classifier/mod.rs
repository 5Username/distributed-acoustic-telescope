use crate::dsp::FeatureVector;

#[derive(Clone, Copy, Debug, PartialEq)]
pub enum EventClass {
    GunshotLike,
    Vehicle,
    Wildlife,
    UndergroundActivity,
    None,
}

pub struct Classification {
    pub class: EventClass,
    pub confidence: f32,
}

pub fn classify(_fv: &FeatureVector) -> Classification {
    Classification {
        class: EventClass::None,
        confidence: 0.0,
    }
}

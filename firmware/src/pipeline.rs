// On-node event pipeline: sample window → features → classify → notice

use crate::classifier::{self, Classification, EventClass};
use crate::dsp::{self, FeatureVector};
use crate::event::EventNotice;
use crate::timing::Timebase;

pub struct NodePipeline {
    pub node_id: u32,
    pub timebase: Timebase,
    pub min_confidence: f32,
}

impl NodePipeline {
    pub fn new(node_id: u32) -> Self {
        NodePipeline {
            node_id,
            timebase: Timebase::default(),
            min_confidence: 0.75,
        }
    }

    /// Process one short analysis window. Returns Some(notice) only if confident.
    /// The sample buffer is the caller's responsibility to clear/reuse.
    pub fn process_window(&mut self, samples: &[i16]) -> Option<EventNotice> {
        let fv: FeatureVector = dsp::extract(samples);
        let Classification { class, confidence } = classifier::classify(&fv);
        if class == EventClass::None || confidence < self.min_confidence {
            return None;
        }
        Some(EventNotice::from_classification(
            self.node_id,
            self.timebase.now_ms(),
            self.timebase.synced,
            class,
            confidence,
            &fv,
        ))
    }
}

use std::sync::Arc;

use crate::normalize::CostRecord;

/// In-memory cost store, replaced by persistent storage in v0.1.
#[derive(Clone, Default)]
pub struct Store {
    records: Arc<Vec<CostRecord>>,
}

impl Store {
    pub fn new(records: Vec<CostRecord>) -> Self {
        Self {
            records: Arc::new(records),
        }
    }

    pub fn records(&self) -> &[CostRecord] {
        &self.records
    }

    pub fn len(&self) -> usize {
        self.records.len()
    }

    pub fn is_empty(&self) -> bool {
        self.records.is_empty()
    }
}

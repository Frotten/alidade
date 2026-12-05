use serde::Serialize;

/// CostRecord is a normalized row from an Azure Cost Management export.
#[derive(Debug, Clone, Serialize)]
pub struct CostRecord {
    pub period: String,
    pub subscription_id: String,
    pub resource_group: String,
    pub resource_id: String,
    pub meter: String,
    pub quantity: String,
    pub cost: String,
    pub currency: String,
}

impl CostRecord {
    /// Heuristic: AKS node resource groups are prefixed with `MC_`.
    pub fn is_aks_related(&self) -> bool {
        let rg = self.resource_group.to_ascii_lowercase();
        let id = self.resource_id.to_ascii_lowercase();
        rg.starts_with("mc_") || id.contains("microsoft.containerservice/managedclusters")
    }
}

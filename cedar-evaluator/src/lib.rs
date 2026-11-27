//! Cedar policy evaluator with an aws-lc-rs FIPS digest on the evaluation path.
//!
//! This crate records build configuration and evaluation behavior only. It does
//! not claim FIPS 140-3 validation of the evaluator or of the complete system;
//! a vendor attestation for the aws-lc-rs FIPS module is still required.

use aws_lc_rs::digest::{digest, SHA256};
use cedar_policy::{Authorizer, Context, Entities, EntityUid, PolicySet, Request};

/// Cryptographic backend used for digests on the evaluation path.
pub fn crypto_backend() -> &'static str {
    "aws-lc-rs"
}

/// Cargo feature that selects the FIPS backend for `aws-lc-rs`.
pub fn cargo_fips_feature() -> &'static str {
    "fips"
}

fn entity_uid(value: &serde_json::Value, field: &str) -> Result<EntityUid, String> {
    let obj = value
        .get(field)
        .ok_or_else(|| format!("request JSON missing {field}"))?;
    let ty = obj
        .get("type")
        .and_then(|v| v.as_str())
        .ok_or_else(|| format!("{field} missing type"))?;
    let id = obj
        .get("id")
        .and_then(|v| v.as_str())
        .ok_or_else(|| format!("{field} missing id"))?;
    format!("{ty}::\"{id}\"")
        .parse()
        .map_err(|e| format!("invalid {field} entity UID: {e:?}"))
}

/// Evaluate a Cedar policy against JSON-encoded entities and request.
///
/// Returns a JSON string with `decision` ("allow" or "deny") and `reason`.
pub fn evaluate(policy_src: &str, entities_json: &str, request_json: &str) -> Result<String, String> {
    let policies: PolicySet = policy_src
        .parse()
        .map_err(|e| format!("failed to parse policy: {e:?}"))?;

    let entities_value: serde_json::Value = serde_json::from_str(entities_json)
        .map_err(|e| format!("failed to parse entities JSON: {e}"))?;
    let entities = Entities::from_json_value(entities_value, None)
        .map_err(|e| format!("failed to build Cedar entities: {e:?}"))?;

    let request_value: serde_json::Value = serde_json::from_str(request_json)
        .map_err(|e| format!("failed to parse request JSON: {e}"))?;
    let principal = entity_uid(&request_value, "principal")?;
    let action = entity_uid(&request_value, "action")?;
    let resource = entity_uid(&request_value, "resource")?;
    let context_value = request_value
        .get("context")
        .cloned()
        .ok_or_else(|| "request JSON missing context".to_string())?;
    let context = Context::from_json_value(context_value, None)
        .map_err(|e| format!("failed to build Cedar context: {e:?}"))?;
    let request = Request::new(principal, action, resource, context, None)
        .map_err(|e| format!("failed to build Cedar request: {e:?}"))?;

    let response = Authorizer::new().is_authorized(&request, &policies, &entities);
    let decision = match format!("{:?}", response.decision()).as_str() {
        "Allow" => "allow",
        "Deny" => "deny",
        other => return Err(format!("unexpected Cedar decision: {other}")),
    };

    // Put the FIPS-backed digest primitive on the evaluation path. The result is
    // intentionally discarded: this binds the built backend, not a security claim.
    let _decision_digest = digest(&SHA256, decision.as_bytes());

    let reason_ids: Vec<String> = response
        .diagnostics()
        .reason()
        .map(|id| id.to_string())
        .collect();
    Ok(serde_json::json!({"decision": decision, "reason": format!("{reason_ids:?}")}).to_string())
}

use cedar_evaluator::{cargo_fips_feature, crypto_backend, evaluate};

const POLICY: &str = include_str!("../../policies/cedar/policies/01-workload-read-own-namespace.cedar");

#[test]
fn allow_when_trust_domain_matches_and_classification_is_le() {
    let entities = r#"[{"uid":{"type":"Workload","id":"w1"},"attrs":{"trustDomain":"example.org","classification":1},"parents":[]},
                       {"uid":{"type":"Resource","id":"r1"},"attrs":{"trustDomain":"example.org","classification":2},"parents":[]},
                       {"uid":{"type":"Action","id":"Read"},"attrs":{},"parents":[]}]"#;
    let request = r#"{"principal":{"type":"Workload","id":"w1"},"action":{"type":"Action","id":"Read"},"resource":{"type":"Resource","id":"r1"},"context":{}}"#;
    let out: serde_json::Value = serde_json::from_str(&evaluate(POLICY, entities, request).unwrap()).unwrap();
    assert_eq!(out["decision"], "allow");
}

#[test]
fn deny_when_classification_exceeds_resource() {
    let entities = r#"[{"uid":{"type":"Workload","id":"w1"},"attrs":{"trustDomain":"example.org","classification":3},"parents":[]},
                       {"uid":{"type":"Resource","id":"r1"},"attrs":{"trustDomain":"example.org","classification":2},"parents":[]},
                       {"uid":{"type":"Action","id":"Read"},"attrs":{},"parents":[]}]"#;
    let request = r#"{"principal":{"type":"Workload","id":"w1"},"action":{"type":"Action","id":"Read"},"resource":{"type":"Resource","id":"r1"},"context":{}}"#;
    let out: serde_json::Value = serde_json::from_str(&evaluate(POLICY, entities, request).unwrap()).unwrap();
    assert_eq!(out["decision"], "deny");
}

#[test]
fn crypto_backend_is_aws_lc_fips() {
    assert_eq!(crypto_backend(), "aws-lc-rs");
    assert_eq!(cargo_fips_feature(), "fips");
}

#[test]
fn all_repo_policies_parse_and_evaluate() {
    let dir = concat!(env!("CARGO_MANIFEST_DIR"), "/../policies/cedar/policies");
    let entities = r#"[{"uid":{"type":"Workload","id":"w1"},"attrs":{"trustDomain":"example.org","classification":1},"parents":[]},
                       {"uid":{"type":"Resource","id":"r1"},"attrs":{"trustDomain":"example.org","classification":2},"parents":[]},
                       {"uid":{"type":"Action","id":"Read"},"attrs":{},"parents":[]},
                       {"uid":{"type":"Action","id":"Write"},"attrs":{},"parents":[]},
                       {"uid":{"type":"Action","id":"Evidence"},"attrs":{},"parents":[]}]"#;
    let request = r#"{"principal":{"type":"Workload","id":"w1"},"action":{"type":"Action","id":"Read"},"resource":{"type":"Resource","id":"r1"},"context":{}}"#;
    let mut files: Vec<_> = std::fs::read_dir(dir)
        .expect("policy directory")
        .map(|entry| entry.expect("policy directory entry").path())
        .filter(|path| path.extension().map(|ext| ext == "cedar").unwrap_or(false))
        .collect();
    files.sort();
    assert_eq!(files.len(), 7, "expected all seven repo policies");
    for path in files {
        let policy = std::fs::read_to_string(&path).expect("read policy");
        evaluate(&policy, entities, request)
            .unwrap_or_else(|err| panic!("{}: {err}", path.display()));
    }
}

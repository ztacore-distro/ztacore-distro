//! CLI wrapper around the Cedar evaluator library.

use std::fs;
use std::process::ExitCode;

fn flag_value(args: &[String], flag: &str) -> Result<String, String> {
    let mut values = args
        .iter()
        .skip_while(|arg| *arg != flag)
        .skip(1)
        .take(1);
    values
        .next()
        .cloned()
        .ok_or_else(|| format!("missing value for {flag}"))
}

fn main() -> ExitCode {
    let args: Vec<String> = std::env::args().collect();
    let result = (|| -> Result<String, String> {
        let policy_path = flag_value(&args, "--policy")?;
        let entities_path = flag_value(&args, "--entities")?;
        let request_path = flag_value(&args, "--request")?;
        let policy = fs::read_to_string(policy_path).map_err(|e| format!("read policy: {e}"))?;
        let entities = fs::read_to_string(entities_path).map_err(|e| format!("read entities: {e}"))?;
        let request = fs::read_to_string(request_path).map_err(|e| format!("read request: {e}"))?;
        cedar_evaluator::evaluate(&policy, &entities, &request)
    })();

    match result {
        Ok(json) => {
            println!("{json}");
            ExitCode::SUCCESS
        }
        Err(err) => {
            eprintln!("cedar-evaluator: {err}");
            ExitCode::FAILURE
        }
    }
}

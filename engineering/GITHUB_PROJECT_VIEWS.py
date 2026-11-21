#!/usr/bin/env python3
"""Create the documented GitHub Projects v2 views with grouping, sorting and filters.

Idempotent: existing view names are skipped. Requires gh auth with project scopes.
"""
import json
import subprocess
import sys

ORG = "ztacore-distro"

# Field IDs are stable per project; fetched from GET /orgs/{org}/projectsV2/{n}/fields.
F1 = {
    "title": 447959541, "assignees": 447959543, "status": 447959544,
    "labels": 447959545, "milestone": 447959547, "gap": 447960355,
    "sprint": 447960392, "priority": 447960428, "owner": 447960451,
    "effort": 447960458, "deps": 447960466, "blocker": 447960479,
    "risk": 447960509,
}
F2 = {
    "title": 447959604, "assignees": 447959605, "status": 447959606,
    "tier": 447960510, "type": 447960541, "stage": 447960555,
    "region": 447960572, "target": 447960601, "actual": 447960604,
    "pipeline": 447960620, "deals": 447960651, "certs": 447960683,
    "fund": 447960684, "last": 447960731, "next": 447960747,
    "next_owner": 447960771, "next_due": 447960805,
}
F3 = {
    "title": 447959702, "assignees": 447959706, "status": 447959710,
    "program": 447960806, "classification": 447960835, "se": 447960875,
    "customer": 447960893, "ao": 447960937, "start": 447960957,
    "end": 447961027, "pilot_status": 447961074, "criteria": 447961103,
    "feedback": 447961136, "phase2": 447961161, "phase2_arr": 447961162,
    "vehicle": 447961176,
}

VIEWS = [
    # P0 Market Readiness
    (1, "Sprint Board", "board", "is:issue is:open label:p0",
     F1["status"], F1["sprint"], [[F1["priority"], "asc"], [F1["effort"], "asc"]],
     [F1["title"], F1["gap"], F1["sprint"], F1["priority"], F1["status"], F1["owner"], F1["effort"]]),
    (1, "Gap Area Roadmap", "table", None,
     F1["gap"], None, [[F1["sprint"], "asc"], [F1["priority"], "asc"]],
     [F1["title"], F1["gap"], F1["sprint"], F1["priority"], F1["status"], F1["owner"], F1["effort"], F1["risk"]]),
    (1, "Sprint Timeline", "roadmap", None, None, None, None, None),
    (1, "Blocker Tracker", "table", "Status:Blocked",
     F1["gap"], None, [[F1["risk"], "desc"]],
     [F1["title"], F1["gap"], F1["sprint"], F1["status"], F1["blocker"], F1["risk"], F1["owner"]]),
    (1, "My Work", "table", "assignee:@me",
     F1["status"], None, [[F1["sprint"], "asc"], [F1["priority"], "asc"]],
     [F1["title"], F1["gap"], F1["sprint"], F1["priority"], F1["status"], F1["owner"]]),

    # Partner Pipeline
    (2, "Pipeline Board", "board", None,
     F2["stage"], None, [[F2["target"], "desc"]],
     [F2["title"], F2["tier"], F2["type"], F2["stage"], F2["target"], F2["actual"], F2["pipeline"], F2["next"]]),
    (2, "Partner Dashboard", "table", None,
     F2["tier"], None, [[F2["target"], "desc"]],
     [F2["title"], F2["tier"], F2["type"], F2["stage"], F2["target"], F2["actual"], F2["pipeline"], F2["certs"]]),
    (2, "Tier 1 Strategic OEMs", "table", 'Partner Tier:"Strategic OEM"',
     F2["stage"], None, [[F2["target"], "desc"]],
     [F2["title"], F2["tier"], F2["stage"], F2["target"], F2["actual"], F2["next"]]),
    (2, "Onboarding Tracker", "table", "Stage:Onboarding",
     F2["tier"], None, None,
     [F2["title"], F2["tier"], F2["stage"], F2["next"], F2["next_owner"], F2["next_due"]]),
    (2, "Revenue Forecast", "table", 'Stage:"Signed" OR Stage:"Active"',
     F2["stage"], None, [[F2["actual"], "desc"]],
     [F2["title"], F2["tier"], F2["stage"], F2["actual"], F2["pipeline"]]),

    # Evidence Pilots
    (3, "Pilot Calendar", "roadmap", None, None, None, None, None),
    (3, "Conversion Funnel", "table", None,
     F3["pilot_status"], None, [[F3["start"], "asc"]],
     [F3["title"], F3["program"], F3["pilot_status"], F3["se"], F3["start"], F3["end"], F3["criteria"]]),
    (3, "SE Workload", "table", None,
     F3["se"], None, [[F3["start"], "asc"]],
     [F3["title"], F3["program"], F3["se"], F3["pilot_status"], F3["start"], F3["phase2_arr"]]),
]


def gh(args, payload=None, check=True):
    cmd = ["gh", "api", *args]
    if payload is not None:
        cmd += ["--input", "-"]
    p = subprocess.run(cmd, input=json.dumps(payload) if payload else None,
                       text=True, capture_output=True)
    if check and p.returncode != 0:
        raise RuntimeError(f"{' '.join(args)}: {p.stderr.strip()[:300]}")
    return p


def existing_views():
    query = """query {
      organization(login: "ztacore-distro") {
        projectsV2(first: 20) {
          nodes { number views(first: 50) { nodes { name } } }
        }
      }
    }"""
    data = json.loads(gh(["graphql", "-f", f"query={query}"]).stdout)
    return {
        p["number"]: {v["name"] for v in p["views"]["nodes"]}
        for p in data["data"]["organization"]["projectsV2"]["nodes"]
    }


def main():
    views = existing_views()
    created = skipped = 0
    for num, name, layout, filt, group, vertical, sort, visible in VIEWS:
        if name in views.get(num, set()):
            print(f"  = project {num}: '{name}' exists")
            skipped += 1
            continue
        payload = {"name": name, "layout": layout}
        if filt:
            payload["filter"] = filt
        if group is not None:
            payload["group_by"] = [group]
        if vertical is not None:
            payload["vertical_group_by"] = [vertical]
        if sort is not None:
            payload["sort_by"] = sort
        if visible is not None:
            payload["visible_fields"] = visible
        gh(["--method", "POST", f"orgs/{ORG}/projectsV2/{num}/views"], payload)
        print(f"  + project {num}: '{name}' ({layout})")
        created += 1
    print(f"Done. created={created}, skipped={skipped}")


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        sys.exit(1)

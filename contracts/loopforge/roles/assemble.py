"""Bind the P03 templates locally. Emit native API bodies without saving or publishing."""

import hashlib
import json
from pathlib import Path
import sys


HERE = Path(__file__).parent
EDGES = (
    ("requirements", "design"),
    ("design", "development"),
    ("design", "review"),
    ("development", "review"),
    ("review", "test"),
)


def compact(value):
    return json.dumps(value, ensure_ascii=False, separators=(",", ":"))


def assemble(*, projectId, runnerId, sandboxProfileId, prefix, workflowId, name, brief):
    if not all(s.strip() for s in (projectId, runnerId, sandboxProfileId, prefix, workflowId, name)):
        raise ValueError("Project, machine, sandbox, prefix and workflow are required")
    registry = json.loads((HERE / "registry.json").read_text(encoding="utf-8"))
    fields = json.loads((HERE / "output-properties.json").read_text(encoding="utf-8"))
    rule, = registry["rules"]
    rule.update(id=f"{prefix}-{rule['id']}", projectId=projectId)
    # Derive the rule identity from the exact text being installed, never from the request.
    if brief.keys() & {"ruleId", "ruleVersion", "ruleSha256"}:
        raise ValueError("The common rule is bound by the template")
    instruction = dict(brief, ruleId=rule["id"], ruleVersion=rule["content"].splitlines()[0].split()[-1],
                       ruleSha256=hashlib.sha256(rule["content"].encode("utf-8")).hexdigest())
    nodes = []
    for agent in registry["agents"]:
        key = agent["id"]
        props = fields["common"] | fields[key]
        schema = dict(type="object", additionalProperties=False, properties=props, required=list(props))
        agent.update(id=f"{prefix}-{key}", projectId=projectId, executionRunnerId=runnerId,
                     rules=[rule["id"]], windowsOutputSchema=compact(schema))
        node = dict(id="step-" + key, type="agent", name=agent["name"], agentId=agent["id"],
                    executionRunnerId=runnerId, executionScope="run", maxAttempts=1, onFailure="fail")
        if key == "requirements":
            node["nodePrompt"] = compact(instruction)
        if key == "design":
            node["defaultTarget"] = "step-review"
        if key == "review":
            node["joinRule"] = "none_failed_min_one_success"
        nodes.append(node)
    edges = []
    for src, dst in EDGES:
        edge = dict(id=f"e-{src}-{dst}", source="step-" + src, target="step-" + dst, when="success")
        if dst == "development":
            edge["condition"] = dict(type="artifact", artifact="design", pointer="/decision", equals="implement")
        edges.append(edge)
    registry["workflow"] = dict(id=workflowId, name=name, version=1, status="draft", projectId=projectId,
                                sandboxProfileId=sandboxProfileId, nodes=nodes, edges=edges)
    return registry


if __name__ == "__main__":
    sys.stdout.buffer.write(compact(assemble(**json.load(sys.stdin.buffer))).encode("utf-8"))

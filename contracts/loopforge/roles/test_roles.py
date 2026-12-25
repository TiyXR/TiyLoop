"""Offline checks of the templates. API readback and runtime gates run separately."""

import hashlib
import json
from pathlib import Path
import unittest

from assemble import assemble


HERE = Path(__file__).parent
SOURCE = "b241670721d1fba6b93ef5eabba56883e27e344f"
# Pin the approved v1 text independently of its editable version line.
RULE_V1_SHA256 = "d04595164c1d1b1264f3ade40d687b959b6477dfc1b6fb3bf4c43c919b4c307d"
PROMPTS_V1_SHA256 = "2792ffb02382e0abcdbaac7481769f4303d4f272e9e0bae316708874eb74813e"
OUTPUTS = {
    "requirements": "requirement",
    "design": "design",
    "development": "change",
    "review": "review",
    "test": "test-report",
}


def unique_fields(pairs):
    result = dict(pairs)
    if len(result) != len(pairs):
        raise ValueError("duplicate JSON field")
    return result


def read_template(name):
    return json.loads((HERE / name).read_text(encoding="utf-8"), object_pairs_hook=unique_fields)


class RoleContracts(unittest.TestCase):
    def setUp(self):
        self.registry = read_template("registry.json")
        self.fields = read_template("output-properties.json")

    def test_native_workflow_bindings(self):
        request = dict(projectId="project", runnerId="machine", sandboxProfileId="native",
                       prefix="fixture", workflowId="check", name="Review", brief={"goal": "中文"})
        data = assemble(**request)
        rule, = data["rules"]
        self.assertEqual(rule["projectId"], "project")
        self.assertEqual(rule["id"], "fixture-tiyloop-common")
        workflow = data["workflow"]
        self.assertEqual((workflow["status"], workflow["sandboxProfileId"]), ("draft", "native"))
        nodes = {n["agentId"]: n for n in workflow["nodes"]}
        self.assertEqual(len(nodes), 5)
        prompt = json.loads(nodes["fixture-requirements"]["nodePrompt"])
        self.assertEqual(prompt, dict(goal="中文", ruleId=rule["id"], ruleVersion=SOURCE, ruleSha256=RULE_V1_SHA256))
        for agent in data["agents"]:
            node = nodes[agent["id"]]
            self.assertEqual(agent["rules"], [rule["id"]])
            self.assertEqual((node["executionRunnerId"], agent["executionRunnerId"]), ("machine", "machine"))
            schema = json.loads(agent["windowsOutputSchema"])
            key = agent["id"].removeprefix("fixture-")
            self.assertEqual(schema["properties"], self.fields["common"] | self.fields[key])
            self.assertCountEqual(schema["required"], schema["properties"])
            self.assertFalse(schema["additionalProperties"])
        self.assertEqual(nodes["fixture-design"]["defaultTarget"], "step-review")
        self.assertEqual(nodes["fixture-review"]["joinRule"], "none_failed_min_one_success")
        self.assertEqual([e["condition"] for e in workflow["edges"] if "condition" in e],
                         [dict(type="artifact", artifact="design", pointer="/decision", equals="implement")])
        self.assertEqual(len(workflow["edges"]), 5)
        with self.assertRaises(ValueError):
            assemble(**(request | {"brief": {"ruleSha256": "old"}}))

    def test_private_roles_and_single_artifact(self):
        self.assertEqual(set(self.registry), {"rules", "agents"})
        agents = self.registry["agents"]
        self.assertCountEqual([a["id"] for a in agents], OUTPUTS.keys())
        for agent in agents:
            name = OUTPUTS[agent["id"]]
            with self.subTest(role=agent["id"]):
                self.assertFalse(agent["shared"])
                self.assertEqual(agent["version"], 1)
                self.assertEqual(agent["executorId"], "codex")
                self.assertEqual((agent["model"], agent["effort"]), ("gpt-6.3-astra", "high"))
                self.assertEqual(agent["loop"], {"enabled": False})
                for key in ("skills", "mcpServers", "verification"):
                    self.assertEqual(agent[key], [])
                self.assertFalse(set(agent) & {"projectId", "executionRunnerId", "hooks",
                                               "platformMcp", "knowledgeBase", "interventions"})
                self.assertEqual(agent["artifactOutputs"], [{
                    "name": name, "path": name + ".json", "mediaType": "application/json", "required": True
                }])
                self.assertIn(name + ".json", agent["prompt"])
                self.assertIn("summary", agent["prompt"])
                self.assertNotIn("{{", agent["prompt"])

    def test_one_versioned_rule(self):
        self.assertEqual(len(self.registry["rules"]), 1)
        rule, = self.registry["rules"]
        self.assertEqual(rule["id"], "tiyloop-common")
        self.assertFalse(rule["shared"] or rule.get("global") or rule.get("workflowIds"))
        self.assertNotIn("projectId", rule)
        self.assertEqual(rule["priority"], 100)
        self.assertEqual(rule["content"].splitlines()[0], f"TiyLoop 共同规则 v1 · {SOURCE}")
        self.assertEqual(hashlib.sha256(rule["content"].encode("utf-8")).hexdigest(), RULE_V1_SHA256)
        self.assertEqual(rule["content"].count("submit_gate_result"), 1)
        prompts = {a["id"]: a["prompt"] for a in self.registry["agents"]}
        text = json.dumps(prompts, sort_keys=True, ensure_ascii=False)
        self.assertEqual(hashlib.sha256(text.encode("utf-8")).hexdigest(), PROMPTS_V1_SHA256)
        for agent in self.registry["agents"]:
            self.assertEqual(agent["rules"], [rule["id"]])
            self.assertIn(f"共同规则 v1（{SOURCE}）", agent["prompt"])

    def test_closed_output_shapes(self):
        self.assertEqual(set(self.fields), {"common", *OUTPUTS})
        common = self.fields["common"]
        for role in OUTPUTS:
            with self.subTest(role=role):
                self.assertTrue(common.keys().isdisjoint(self.fields[role]))
                properties = common | self.fields[role]
                self.assertEqual(properties["role"]["enum"], [role])
                for field in properties.values():
                    if field["type"] == "array":
                        field = field["items"]
                    if field["type"] == "object":
                        self.assertFalse(field["additionalProperties"])
                        self.assertCountEqual(field["required"], field["properties"].keys())

    def test_requirements_to_design_handoff(self):
        brief = {
            "requirementId": "R-12", "revision": 2, "repository": "sample",
            "baselineSha": "a" * 40, "service": "import", "ruleVersion": SOURCE,
            "acceptanceIds": ["A1"],
        }
        result = {
            **brief, "roleVersion": 1, "role": "requirements",
            "summary": "R-12 修订 2，仅核对导入服务。按 A1 保留中文名称，详见 requirement.json。请设计核实已有能力。",
            "goal": "导入时保留名称", "nonGoals": ["导出"], "materials": ["import/reader.py"],
            "exclusions": ["export/"], "superseded": ["将名称改为编号"],
            "relatedTasks": [], "openQuestions": [],
            "criteria": [{"id": "A1", "expected": "名称为华东时，导入后仍为华东"}],
        }
        self.assertEqual(set(result), self.fields["common"].keys() | self.fields["requirements"].keys())
        self.assertEqual(set(result["criteria"][0]), self.fields["requirements"]["criteria"]["items"]["properties"].keys())
        self.assertEqual(set(brief), self.fields["common"].keys() - {"summary", "roleVersion"})
        self.assertNotIn("superseded", self.fields["design"])
        self.assertNotIn("将名称改为编号", result["summary"])

    def test_design_and_candidate_evidence(self):
        design = self.fields["design"]
        self.assertEqual(design["decision"], {
            "type": ["string", "null"], "enum": ["reuse", "configure", "implement", None]
        })
        source = design["sources"]["items"]
        self.assertIn("url", source["required"])
        self.assertEqual(source["properties"]["url"], {"type": "string"})
        for key in ("searchQueries", "allowedFiles", "dependencies", "removeDependencies", "exceptionIds"):
            self.assertEqual(design[key], {"type": "array", "items": {"type": "string"}})
        self.assertEqual(self.fields["development"]["candidateSha"]["type"], ["string", "null"])
        for role in ("review", "test"):
            self.assertEqual(self.fields[role]["candidateSha"]["type"], "string")
            self.assertEqual(self.fields[role]["configurationDigest"]["type"], ["string", "null"])
        case = self.fields["test"]["cases"]["items"]["properties"]
        self.assertEqual(case["exitCode"]["type"], ["integer", "null"])
        self.assertCountEqual(case["status"]["enum"], ["PASS", "FAIL", "SKIPPED", "NOT_RUN", "BLOCKED"])


if __name__ == "__main__":
    unittest.main()

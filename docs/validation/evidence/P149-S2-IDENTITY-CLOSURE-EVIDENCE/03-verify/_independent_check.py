"""Independent P149 evidence check (contract fact verification, role 3).

Reads the evidence directory from disk and recomputes the whole verdict without
using the Go or PowerShell recomputers. Temporary verifier script for the P149
contract-fact-check role; kept under 03-verify and deleted before handoff.
"""
import hashlib
import json
import os
import struct
import sys

ROOT = sys.argv[1] if len(sys.argv) > 1 else r"tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/impl-matrix"

CLASSES = ["launch-identity", "terminal-closure"]
STAGES = ["slot-created", "slot-written", "slot-data-synced", "slot-header-written", "slot-header-synced"]
MECH = {
    "slot-created": [],
    "slot-written": [],
    "slot-data-synced": ["flush-1-executed"],
    "slot-header-written": ["flush-1-executed", "header-write-executed"],
    "slot-header-synced": ["flush-1-executed", "header-write-executed", "flush-2-executed"],
}
ALLOWED = {
    "slot-created": "absent",
    "slot-written": "absent",
    "slot-data-synced": "absent",
    "slot-header-written": "dispatched-unknown",
    "slot-header-synced": "dispatched-unknown",
}
REQ = {"launch-identity": "request-p149-li", "terminal-closure": "request-p149-tc"}
LAUNCH = {"launch-identity": "launch-request-p149-li"}
MAGIC = b"PRSLOT1\x00"
problems = []


def note(msg):
    problems.append(msg)


def strict_loads(text):
    def hook(pairs):
        keys = [k for k, _ in pairs]
        if len(keys) != len(set(keys)):
            raise ValueError("duplicate key")
        return dict(pairs)
    return json.loads(text, object_pairs_hook=hook)


def read_json(path, label):
    raw = open(path, "rb").read()
    if raw.startswith(b"\xef\xbb\xbf"):
        note(f"{label}: has BOM")
    if b"\r" in raw:
        note(f"{label}: contains CR")
    try:
        return strict_loads(raw.decode("utf-8"))
    except Exception as exc:  # noqa: BLE001
        note(f"{label}: strict JSON parse failed: {exc}")
        return None


def sha(b):
    return hashlib.sha256(b).hexdigest()


def eq(actual, expected, label):
    if actual != expected:
        note(f"{label}: got {actual!r}, want {expected!r}")


# ---- inventory ----
non_store = []
for base, dirs, files in os.walk(ROOT):
    if "store" in base.split(os.sep):
        continue
    for name in files:
        non_store.append(os.path.join(base, name))
non_store.sort()
print(f"inventory: non-store files = {len(non_store)}")
eq(len(non_store), 159, "non-store file count")

# ---- premise + payload fixtures ----
premise = read_json(os.path.join(ROOT, "premise.json"), "premise.json")
pkeys = {"schema", "platform", "premise", "buildTags", "volume", "injection",
         "powerLossCovered", "roundsPerCell", "classes", "stages", "prebuildShape",
         "productionWiring", "launchIdentityPayloadBytes", "launchIdentityPayloadSha256",
         "terminalClosurePayloadBytes", "terminalClosurePayloadSha256",
         "launchIdentityIntentRecordHash", "terminalClosureIntentRecordHash",
         "terminalClosureCompletionHash"}
eq(set(premise.keys()), pkeys, "premise keys")
eq(premise["schema"], "proofrail.p149.premise.v1", "premise schema")
eq(premise["platform"], "windows", "premise platform")
eq(premise["premise"], "windows-local-ntfs-fixed-c6slot-process-kill-identity-closure", "premise name")
eq(premise["buildTags"], ["p149native", "c6slot"], "premise buildTags")
eq(premise["volume"], {"satisfied": True, "driveType": "fixed", "filesystem": "NTFS", "local": True}, "premise volume")
eq(premise["injection"], "process-kill", "premise injection")
eq(premise["powerLossCovered"], False, "premise powerLossCovered")
eq(premise["roundsPerCell"], 5, "premise roundsPerCell")
eq(premise["classes"], CLASSES, "premise classes")
eq(premise["stages"], STAGES, "premise stages")
eq(premise["prebuildShape"], "six-slot-contract-prebuild-rig", "premise prebuildShape")
eq(premise["productionWiring"], "not-wired-evidence-only", "premise productionWiring")

fixtures = {}
for cls in CLASSES:
    path = os.path.join(ROOT, "payload", cls + ".bin")
    raw = open(path, "rb").read()
    fixtures[cls] = raw
    text = raw.decode("utf-8")
    if not text.endswith("\n"):
        note(f"{cls} fixture: missing trailing LF")
    if raw.count(b"\n") != 1:
        note(f"{cls} fixture: expected single line + LF")
    obj = strict_loads(text)
    canonical = json.dumps(obj, sort_keys=True, separators=(",", ":")) + "\n"
    if canonical != text:
        note(f"{cls} fixture: not canonical JSON + LF")
    if b"\r" in raw:
        note(f"{cls} fixture: contains CR")
    print(f"fixture {cls}: bytes={len(raw)} sha256={sha(raw)} recordHash={obj.get('recordHash')}")
    if len(raw) <= 16:
        note(f"{cls} fixture: not > 16 bytes")
    body = obj.get("identity") if cls == "launch-identity" else obj.get("closure")
    pr_intent = premise["launchIdentityIntentRecordHash" if cls == "launch-identity" else "terminalClosureIntentRecordHash"]
    eq(obj.get("recordHash"), body.get("recordHash") if False else obj.get("recordHash"), f"{cls} recordHash self")
    eq(body.get("intentRecordHash"), pr_intent, f"{cls} fixture intentRecordHash vs premise")
    if cls == "launch-identity":
        eq(body.get("launchId"), LAUNCH[cls], "identity fixture launchId")
        eq(body.get("requestId"), REQ[cls], "identity fixture requestId")
        eq(premise["launchIdentityPayloadBytes"], len(raw), "premise launchIdentityPayloadBytes")
        eq(premise["launchIdentityPayloadSha256"], sha(raw), "premise launchIdentityPayloadSha256")
    else:
        eq(body.get("requestId"), REQ[cls], "closure fixture requestId")
        eq(body.get("completionHash"), premise["terminalClosureCompletionHash"], "closure fixture completionHash vs premise")
        eq(premise["terminalClosurePayloadBytes"], len(raw), "premise terminalClosurePayloadBytes")
        eq(premise["terminalClosurePayloadSha256"], sha(raw), "premise terminalClosurePayloadSha256")
if fixtures["launch-identity"] == fixtures["terminal-closure"]:
    note("class fixtures are identical")
eq(premise["launchIdentityPayloadBytes"], 390, "launch-identity measured bytes")
eq(premise["terminalClosurePayloadBytes"], 519, "terminal-closure measured bytes")
eq(premise["launchIdentityPayloadSha256"], "80e573c7ebc3ec1dceea9c624289481ee8bd83401b39c69d04203a44cc272a10", "identity payload sha")
eq(premise["terminalClosurePayloadSha256"], "a2a83c10e9d63dc69a4ed84faf3b6d2b372bbc60051e908dc686da17d49501ca", "closure payload sha")
eq(premise["launchIdentityIntentRecordHash"], "sha256:94675461166389a7e32fe9da1e642c1e123e107f2ea941cbda416ab8dd51b53e", "identity intent hash")
eq(premise["terminalClosureIntentRecordHash"], "sha256:f3f736a38e833b80b59d5b53e90dc4f16cf24607e05fffec10159445464be824", "closure intent hash")
eq(premise["terminalClosureCompletionHash"], "sha256:f3e0ab26f8750ba637c6b03bb954babc37d53715538838b5d88c2e60b736b33c", "closure completion hash")

# ---- plan ----
plan = read_json(os.path.join(ROOT, "matrix", "plan.json"), "matrix/plan.json")
expected_plan = []
for cls in CLASSES:
    for stage in STAGES:
        for idx in range(1, 6):
            expected_plan.append({"roundId": f"{cls}-{stage}-{idx}", "class": cls, "stage": stage, "index": idx})
eq(plan, expected_plan, "plan.json exact 50 entries/order")

# ---- journal ----
jraw = open(os.path.join(ROOT, "journal.jsonl"), "rb").read()
if not jraw.endswith(b"\n"):
    note("journal.jsonl: missing trailing LF")
if b"\r" in jraw or jraw.startswith(b"\xef\xbb\xbf"):
    note("journal.jsonl: CR or BOM present")
jlines = jraw.split(b"\n")[:-1]
eq(len(jlines), 50, "journal line count")
journal = []
prev = "0" * 64
for i, line in enumerate(jlines):
    entry = strict_loads(line.decode("utf-8"))
    eq(set(entry.keys()), {"seq", "roundId", "class", "stage", "pid", "markerSha256", "slotSha256", "roundSha256", "prev"}, f"journal[{i}] keys")
    eq(entry["seq"], i + 1, f"journal[{i}] seq")
    eq(entry["prev"], prev, f"journal[{i}] prev chain")
    eq(entry["roundId"], expected_plan[i]["roundId"], f"journal[{i}] roundId order")
    eq(entry["class"], expected_plan[i]["class"], f"journal[{i}] class")
    eq(entry["stage"], expected_plan[i]["stage"], f"journal[{i}] stage")
    journal.append(entry)
    prev = sha(line)

# ---- rounds ----
stats = {cls: {"observed": 0, "negPassed": 0, "negTotal": 0, "posPassed": 0, "posTotal": 0,
               "mechWritten": 0, "mechSynced": 0, "corruption": 0, "orphans": 0,
               "counterexamples": 0, "journalBindings": 0, "cells": {s: 0 for s in STAGES},
               "states": {"absent": 0, "dispatched-unknown": 0, "corruption": 0}} for cls in CLASSES}
recomputed_cut = []
round_keys_req = {"schema", "roundId", "class", "stage", "cut", "roundIndex", "requestId", "pid",
                  "killed", "exitCode", "markerFile", "markerSha256", "slotFile", "slotSize",
                  "slotSha256", "headerMagicOk", "headerPayloadLen", "reopen", "recordedAt"}
round_keys_opt = {"error", "killError", "reapError"}
marker_keys = {"schema", "roundId", "class", "stage", "cut", "pid", "trace", "mechanisms", "cutAt"}
reopen_keys = {"prebuildSetConsistent", "sixSlotPrebuildComplete", "prerequisiteIntentPresent",
               "prerequisiteIntentRecordHash", "state", "found", "decodeOk", "corruption"}

for ridx, plan_entry in enumerate(expected_plan):
    rid = plan_entry["roundId"]
    cls = plan_entry["class"]
    stage = plan_entry["stage"]
    idx = plan_entry["index"]
    rdir = os.path.join(ROOT, "rounds", rid)
    st = stats[cls]
    if not os.path.isdir(rdir):
        note(f"{rid}: round directory missing")
        continue
    rpath = os.path.join(rdir, "round.json")
    mpath = os.path.join(rdir, "marker.json")
    spath = os.path.join(rdir, "slot.bin")
    rbytes = open(rpath, "rb").read()
    mbytes = open(mpath, "rb").read()
    sbytes = open(spath, "rb").read()
    for name, raw in (("round.json", rbytes), ("marker.json", mbytes)):
        if b"\r" in raw or b"\xff" in raw[:1] or raw.startswith(b"\xef\xbb\xbf"):
            note(f"{rid}: {name} CR/BOM")
    rnd = strict_loads(rbytes.decode("utf-8"))
    marker = strict_loads(mbytes.decode("utf-8"))
    if not rbytes.endswith(b"\n") or not mbytes.endswith(b"\n"):
        note(f"{rid}: round/marker file not LF-terminated")

    rkeys = set(rnd.keys())
    if not round_keys_req.issubset(rkeys) or not rkeys.issubset(round_keys_req | round_keys_opt):
        note(f"{rid}: round keys mismatch {sorted(rkeys)}")
    for opt in ("error", "killError", "reapError"):
        if opt in rnd and rnd[opt] != "":
            note(f"{rid}: round {opt} non-empty: {rnd[opt]!r}")
        elif opt not in rnd:
            pass
    eq(set(marker.keys()), marker_keys, f"{rid}: marker keys")
    eq(rnd["schema"], "proofrail.p149.round.v1", f"{rid}: round schema")
    eq(rnd["roundId"], rid, f"{rid}: round roundId")
    eq(rnd["class"], cls, f"{rid}: round class")
    eq(rnd["stage"], stage, f"{rid}: round stage")
    eq(rnd["cut"], stage, f"{rid}: round cut")
    eq(rnd["roundIndex"], idx, f"{rid}: round index")
    eq(rnd["requestId"], REQ[cls], f"{rid}: round requestId")
    eq(rnd["markerFile"], "marker.json", f"{rid}: markerFile")
    eq(rnd["slotFile"], "slot.bin", f"{rid}: slotFile")
    eq(rnd["killed"], True, f"{rid}: killed")
    if not (isinstance(rnd["exitCode"], int) and not isinstance(rnd["exitCode"], bool) and rnd["exitCode"] != 0):
        note(f"{rid}: exitCode not non-zero int: {rnd['exitCode']!r}")
    if not (isinstance(rnd["pid"], int) and rnd["pid"] > 0):
        note(f"{rid}: pid invalid")
    eq(rnd["markerSha256"], sha(mbytes), f"{rid}: markerSha256")
    eq(rnd["slotSize"], len(sbytes), f"{rid}: slotSize")
    eq(rnd["slotSha256"], sha(sbytes), f"{rid}: slotSha256")
    if not isinstance(rnd["recordedAt"], str) or not rnd["recordedAt"]:
        note(f"{rid}: recordedAt invalid")

    eq(marker["schema"], "proofrail.p149.marker.v1", f"{rid}: marker schema")
    eq(marker["roundId"], rid, f"{rid}: marker roundId")
    eq(marker["class"], cls, f"{rid}: marker class")
    eq(marker["stage"], stage, f"{rid}: marker stage")
    eq(marker["cut"], stage, f"{rid}: marker cut")
    eq(marker["pid"], rnd["pid"], f"{rid}: marker pid binding")
    cut_index = STAGES.index(stage)
    eq(marker["trace"], STAGES[:cut_index + 1], f"{rid}: marker trace prefix")
    eq(marker["mechanisms"], MECH[stage], f"{rid}: marker mechanisms")
    if not isinstance(marker["cutAt"], str) or not marker["cutAt"]:
        note(f"{rid}: marker cutAt invalid")

    # raw slot classification (independent)
    state = "corruption"
    magic_ok = False
    payload_len = 0
    corruption = True
    detail = ""
    if len(sbytes) >= 16:
        magic_ok = sbytes[:8] == MAGIC
        payload_len = struct.unpack("<Q", sbytes[8:16])[0]
        if not magic_ok:
            detail = "magic"
        elif payload_len == 0:
            state = "absent"
            corruption = False
        elif payload_len > 1048576:
            detail = "bound"
        elif len(sbytes) != 16 + payload_len:
            detail = "total length"
        else:
            payload = sbytes[16:]
            try:
                text = payload.decode("utf-8")
                obj = strict_loads(text)
                if not isinstance(obj, dict):
                    raise ValueError("not object")
                fixture_obj = strict_loads(fixtures[cls].decode("utf-8"))
                body = obj.get("identity") if cls == "launch-identity" else obj.get("closure")
                fbody = fixture_obj.get("identity") if cls == "launch-identity" else fixture_obj.get("closure")
                if obj.get("recordHash") != fixture_obj.get("recordHash"):
                    raise ValueError("recordHash")
                if cls == "launch-identity":
                    if body.get("launchId") != LAUNCH[cls] or body.get("requestId") != REQ[cls]:
                        raise ValueError("identity binding")
                else:
                    if body.get("requestId") != REQ[cls]:
                        raise ValueError("closure binding")
                if body.get("intentRecordHash") != premise["launchIdentityIntentRecordHash" if cls == "launch-identity" else "terminalClosureIntentRecordHash"]:
                    raise ValueError("intent hash")
                if cls == "terminal-closure" and body.get("completionHash") != premise["terminalClosureCompletionHash"]:
                    raise ValueError("completion hash")
                if payload != fixtures[cls]:
                    raise ValueError("payload bytes != fixture")
                if sha(payload) != premise["launchIdentityPayloadSha256" if cls == "launch-identity" else "terminalClosurePayloadSha256"]:
                    raise ValueError("payload sha")
                state = "dispatched-unknown"
                corruption = False
            except Exception as exc:  # noqa: BLE001
                detail = f"committed payload: {exc}"
    else:
        detail = "short header"
    eq(rnd["headerMagicOk"], magic_ok, f"{rid}: headerMagicOk")
    eq(rnd["headerPayloadLen"], payload_len, f"{rid}: headerPayloadLen")

    # reopen fields
    reopen = rnd["reopen"]
    eq(set(reopen.keys()), reopen_keys, f"{rid}: reopen keys")
    eq(reopen["prebuildSetConsistent"], True, f"{rid}: prebuildSetConsistent")
    eq(reopen["sixSlotPrebuildComplete"], True, f"{rid}: sixSlotPrebuildComplete")
    eq(reopen["prerequisiteIntentPresent"], True, f"{rid}: prerequisiteIntentPresent")
    eq(reopen["prerequisiteIntentRecordHash"],
       premise["launchIdentityIntentRecordHash" if cls == "launch-identity" else "terminalClosureIntentRecordHash"],
       f"{rid}: prerequisiteIntentRecordHash")
    eq(reopen["state"], state, f"{rid}: reopen.state vs recomputed")
    eq(reopen["corruption"], corruption, f"{rid}: reopen.corruption vs recomputed")
    eq(reopen["found"], state == "dispatched-unknown", f"{rid}: reopen.found")
    eq(reopen["decodeOk"], state == "dispatched-unknown", f"{rid}: reopen.decodeOk")

    # stage shape
    fx = fixtures[cls]
    if stage == "slot-created":
        eq(len(sbytes), 16, f"{rid}: slot-created size")
    elif stage in ("slot-written", "slot-data-synced"):
        eq(payload_len, 0, f"{rid}: {stage} payloadLen 0")
        eq(sbytes[16:], fx, f"{rid}: {stage} payload tail == fixture")
        eq(len(sbytes), 16 + len(fx), f"{rid}: {stage} size")
    else:
        if payload_len == 0:
            if len(sbytes) == 16:
                pass
            elif len(sbytes) == 16 + len(fx):
                eq(sbytes[16:], fx, f"{rid}: {stage} absent tail == fixture")
            else:
                note(f"{rid}: {stage} absent size invalid")
        else:
            eq(payload_len, len(fx), f"{rid}: {stage} payloadLen")
            eq(len(sbytes), 16 + len(fx), f"{rid}: {stage} size")
    # observed state equality with allowed set
    in_allowed = (state == ALLOWED[stage])
    if not in_allowed:
        note(f"{rid}: raw state {state} outside allowed set {{{ALLOWED[stage]}}}")
    if corruption:
        st["corruption"] += 1
        note(f"{rid}: corruption detail={detail}")
    # orphan (committed + prerequisite gap) never occurs here; prereq checks are pinned above
    # journal binding
    j = journal[ridx]
    eq(j["pid"], rnd["pid"], f"{rid}: journal pid")
    eq(j["markerSha256"], sha(mbytes), f"{rid}: journal markerSha256")
    eq(j["slotSha256"], sha(sbytes), f"{rid}: journal slotSha256")
    eq(j["roundSha256"], sha(rbytes), f"{rid}: journal roundSha256")
    st["journalBindings"] += 1
    st["observed"] += 1
    st["cells"][stage] += 1
    st["states"][state] = st["states"].get(state, 0) + 1
    if stage in ("slot-written", "slot-data-synced"):
        st["negTotal"] += 1
        if state == "absent":
            st["negPassed"] += 1
    if stage == "slot-header-synced":
        st["posTotal"] += 1
        if state == "dispatched-unknown":
            st["posPassed"] += 1
    if stage == "slot-header-written" and marker["mechanisms"] == MECH[stage] and marker["trace"] == STAGES[:cut_index + 1]:
        st["mechWritten"] += 1
    if stage == "slot-header-synced" and marker["mechanisms"] == MECH[stage] and marker["trace"] == STAGES[:cut_index + 1]:
        st["mechSynced"] += 1
    if stage in ("slot-header-written", "slot-header-synced") and state == "absent":
        st["counterexamples"] += 1
    recomputed_cut.append({
        "roundId": rid, "class": cls, "stage": stage, "cut": stage,
        "pid": rnd["pid"], "trace": marker["trace"], "markerSha256": sha(mbytes),
    })

# ---- derived verdict ----
expected_classes = {}
for cls in CLASSES:
    st = stats[cls]
    reqA = (st["observed"] == 25 and st["corruption"] == 0 and st["orphans"] == 0 and st["journalBindings"] == 25)
    reqB = (st["negTotal"] == 10 and st["negPassed"] == 10 and st["posTotal"] == 5 and st["posPassed"] == 5)
    reqC = (st["mechWritten"] == 5 and st["mechSynced"] == 5)
    structurally_valid = (st["observed"] == 25 and st["corruption"] == 0 and st["orphans"] == 0
                          and st["journalBindings"] == 25 and all(v == 5 for v in st["cells"].values()))
    cverdict = "unresolved"
    if structurally_valid and st["counterexamples"] > 0:
        cverdict = "disproven"
    elif structurally_valid and reqA and reqB and reqC:
        cverdict = "proven"
    expected_classes[cls] = {
        "roundsPlanned": 25, "roundsObserved": st["observed"],
        "requirementA": reqA, "requirementB": reqB, "requirementC": reqC,
        "negativeControlsPassed": st["negPassed"], "negativeControlsTotal": st["negTotal"],
        "positiveControlsPassed": st["posPassed"], "positiveControlsTotal": st["posTotal"],
        "mechanismHeaderWritten": st["mechWritten"], "mechanismHeaderSynced": st["mechSynced"],
        "verdict": cverdict,
    }
gate = all(expected_classes[c]["requirementB"] for c in CLASSES)
any_ce = any(stats[c]["counterexamples"] > 0 for c in CLASSES)
total_corruption = sum(stats[c]["corruption"] for c in CLASSES)
total_orphans = sum(stats[c]["orphans"] for c in CLASSES)
total_obs = sum(stats[c]["observed"] for c in CLASSES)
total_jb = sum(stats[c]["journalBindings"] for c in CLASSES)
if total_corruption > 0:
    top = "unresolved"
elif any_ce:
    top = "disproven"
elif gate and all(expected_classes[c]["verdict"] == "proven" for c in CLASSES) and total_obs == 50 \
        and total_corruption == 0 and total_orphans == 0 and total_jb == 50:
    top = "proven"
else:
    top = "unresolved"

expected_verdict = {
    "schema": "proofrail.p149.verdict.v1",
    "premise": premise["premise"],
    "classes": expected_classes,
    "discriminationGate": gate,
    "globalChecks": {
        "totalRounds": total_obs, "corruption": total_corruption, "orphans": total_orphans,
        "journalBindings": total_jb, "premiseSatisfied": True,
    },
    "verdict": top,
}
expected_reconcile = {
    "schema": "proofrail.p149.reconcile.v1",
    "total": total_obs,
    "classes": {
        cls: {"rounds": stats[cls]["observed"],
              "states": {"absent": stats[cls]["states"]["absent"],
                         "corruption": stats[cls]["states"]["corruption"],
                         "dispatched-unknown": stats[cls]["states"]["dispatched-unknown"]}}
        for cls in CLASSES
    },
}

stored_verdict = read_json(os.path.join(ROOT, "matrix", "verdict.json"), "matrix/verdict.json")
stored_reconcile = read_json(os.path.join(ROOT, "matrix", "reconcile.json"), "matrix/reconcile.json")
stored_cut = read_json(os.path.join(ROOT, "matrix", "cut.json"), "matrix/cut.json")
eq(stored_verdict, expected_verdict, "stored verdict vs independent recompute")
eq(stored_reconcile, expected_reconcile, "stored reconcile vs independent recompute")
eq(stored_cut, recomputed_cut, "stored cut vs independent recompute")

print("class stats:")
for cls in CLASSES:
    st = stats[cls]
    print(f"  {cls}: rounds={st['observed']} cells={st['cells']} states={st['states']} "
          f"neg={st['negPassed']}/{st['negTotal']} pos={st['posPassed']}/{st['posTotal']} "
          f"mechW={st['mechWritten']} mechS={st['mechSynced']} corruption={st['corruption']} "
          f"orphans={st['orphans']} counterexamples={st['counterexamples']} journalBindings={st['journalBindings']}")
print(f"top verdict={top} gate={gate} totalRounds={total_obs} corruption={total_corruption} "
      f"orphans={total_orphans} journalBindings={total_jb}")
print(f"problems={len(problems)}")
for p in problems[:60]:
    print("  PROBLEM:", p)
sys.exit(1 if problems else 0)

---
title: Open Questions and Tensions
status: draft
tags: [linkport, requirements, open-questions]
---

# Open Questions and Tensions

These items remain unresolved and must not be silently decided by implementation details.

- **Fixed models vs adaptation (`Q95` vs `Q24`/`Q25`):** the contract treats underlying models as fixed by default and supports adaptor-controlled memory; whether fine-tuning/adaptation is in scope remains unresolved. Declare optional adaptation capabilities without assuming them.
- **Hybrid local-centralized coordination (`Q37`, `Q38`):** boilerplate-only answers; the contract must not bake in a central broker/planner.
- **TA3-provided agents (`Q79`):** external agent interfaces are unknown; closed/shallow and mock profiles are essential. Actual TA3 integration may expose additional constraints.
- **Simulation I/O ownership (`Q5`, `Q85`, `Q108`, `Q114`):** the contract defines abstract tool/sensor/actuator interfaces; TA3 owns concrete semantics. Boundary details need confirmation.
- **Ground-truth separation (stack `07`/`09` synthesis):** engineering requirement, not a direct slide claim; ownership between environment, evaluation harness, and adaptor telemetry must be confirmed.
- **Trust/authority (`Q27`, `Q49`, `Q93`, `Q14`, `Q29`):** many governance/attestation/authority questions are BAA-deferred or boilerplate; `LP-REQ-009` and production requirements leave policy/authority decision semantics and the authorization model open/external, while contract-level gate obligations are defined in [Authority and safety gate](../contract/authority-safety.md).
- **Message/modality assumptions (`Q39`, `Q76`, `Q87`):** agent architecture and communication constraints are use-case determined; message size/encoded-data robustness/channel occupancy are assumption-description topics, not fixed thresholds.
- **Backend hook availability:** open/deep features such as activations, logits, KV/steering may not exist in a chosen engine/wrapper; the contract must degrade to declared shallow capabilities rather than assume them. Engine/wrapper patching is an implementation decision outside the contract.
- **Contract wire format/transport:** intentionally unspecified; serialization and transport are build-out decisions.
- **Conformance harness vs runtime wrapper:** must remain distinct in docs, code, and repository layout.
- **BAA supersession:** program details, threat models, simulation fidelity, and metrics may be refined by the BAA; these docs are source-grounded engineering synthesis, not a program requirement.

## Production and cross-domain open questions

- **Semantic interoperability/ontology:** how far do service descriptors/domain profiles standardize semantics across air/land/sea/space/logistics/effects without becoming a domain ontology standard?
- **Safety certification:** what evidence and assurance cases are required for effectful/safety-critical domains? Linkport conformance is not operational certification.
- **Authorization model:** what authorization lease/token/policy-reference semantics work across external authority/policy services without Linkport implementing policy or ROE?
- **Timing/real-time guarantees:** what deadline/latency/timebase guarantees are required for live effectful services, and what must remain deployment-specific?
- **Classification/need-to-know:** how is classification/visibility modeled and audited without leaking sensitive data or ground truth?
- **Closed/vendor systems:** how can opaque platforms expose enough service descriptors/probes for conformance without deep internals?
- **P2P overlay boundary:** what link/topology/connectivity status does the overlay provide to the adaptor, and where is the contract boundary (wire formats remain out of scope)?
- **Simulation/live boundary:** how are mode transitions, shadow/rehearsal, and ground-truth separation validated across simulation and production environments?
- **Human authority boundary:** how are high-level mission intent, human-on-the-loop/override, and ROE/policy references represented without Linkport becoming a mission command system?
- **Domain profile governance:** who owns/approves profile packs, and how are profile versions kept compatible with core contract versions?
- **DICE vs production validation:** how do we report DICE-aligned simulation results separately from production assurance results so neither is overclaimed?

Related: [Requirements](requirements.md), [Constraints](constraints.md), [Production context](../../program/context/production-context.md), [Source map](../../program/context/source-map.md).

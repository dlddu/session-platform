# 2026-12-24-control-plane-monitor-work-slice — 제어 평면 모니터·작업 축 주석 필요성 판정

- 판정일: 2026-12-24 · 대상: `dlddu/session-platform` · 모델 `tbm_session-platform-comment-necessity`
- 범위: 원장 L 표면 20행 399줄(정의 「판정 슬라이스」의 400줄 예산 안) · 제거 16 · 유지 383

좌표는 심볼 이름으로 적는다(R6 — 줄 번호 좌표 금지).

## 제거 목록

| 좌표 | 유형 | 사유 |
| --- | --- | --- |
| `control-plane/internal/api/work_monitor_round.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/api/work_monitor_round.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/api/work_monitor_round.go · monitorRoundManager` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/api/work_monitor_round.go · readWorkMonitorRound` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/service/monitor_round.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/service/monitor_round.go · WorkMonitorRound` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/session/turn_public_event_test.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/session/work_monitor.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/session/work_monitor.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/session/work_monitor.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/session/work_monitor.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/session/work_monitor.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/session/work_monitor.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/session/work_monitor_round.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/session/work_monitor_round.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |
| `control-plane/internal/session/work_monitor_round.go · (파일 앞)` | 장식·구분선 | 주석이 없는 구분 줄이라 필요 사유를 한 문장으로 댈 수 없다 — 지운다. |

## 유지 목록

| 좌표 | 묶음 | 필요 사유 |
| --- | --- | --- |
| `control-plane/internal/adapter/checkpointstore/auto_archive_test.go · PresignPutObject` | 2줄 | // The URL must not outlive the credentials that signed it. |
| `control-plane/internal/adapter/checkpointstore/auto_archive_test.go · TestAutoArchiveTargetRefusesShortLivedCredentials` | 2줄 | // A real signature: path-style against an S3-compatible endpoint, valid for // two hours, and with no checksum the archive upload could... |
| `control-plane/internal/adapter/configmap/writes_only_here_test.go · (파일 앞)` | 5줄 | // Constraint C5 (docs/constraints.md): session records are written only through // this package's Store, so every write goes through its... |
| `control-plane/internal/adapter/k8s/shell_security.go · (파일 앞)` | 3줄 | // ShellUserID is the identity a shell session's container runs as. |
| `control-plane/internal/adapter/k8s/shell_security.go · ShellUserID` | 4줄 | // shellSecurityContext confines the one workload that runs arbitrary user // commands. |
| `control-plane/internal/adapter/k8s/shell_security.go · shellSecurityContext` | 3줄 | // workloadPodSecurityContext gives a hardened pod (a shell) an fsGroup so the // state EmptyDir, and the restore that renames a state ro... |
| `control-plane/internal/adapter/k8s/workload_pod_profile_test.go · (파일 앞)` | 1줄 | // profileFile is the one file in this package allowed to name a workload type. |
| `control-plane/internal/adapter/k8s/workload_pod_profile_test.go · profileFile` | 4줄 | // Constraint C6 (docs/constraints.md): what differs between workload types' // pods is declared once, in workloadPodProfiles. |
| `control-plane/internal/adapter/k8s/workload_pod_profile_test.go · TestPodAssemblyDoesNotCompareWorkloadTypes` | 2줄 | // Every type the catalog offers has a pod profile, and no profile names a type // the catalog does not know, so the two lists cannot dri... |
| `control-plane/internal/api/work_monitor_round.go · (파일 앞)` | 10줄 | // The monitor's regular round over the REST surface (AC-P5): read it, turn it // on, turn it off. |
| `control-plane/internal/api/work_monitor_round.go · (파일 앞)` | 3줄 | // monitorRoundManager is the manager capability behind AC-P5. |
| `control-plane/internal/api/work_monitor_round.go · monitorRoundManager` | 6줄 | // readWorkMonitorRound answers whether the session's regular monitoring round // is on, how often it runs and when it next runs. |
| `control-plane/internal/api/work_monitor_round.go · readWorkMonitorRound` | 6줄 | // setWorkMonitorRound turns the round on at an interval, or off, and answers // with the round as the scheduler holds it afterwards. |
| `control-plane/internal/api/work_test.go · str` | 3줄 | // workFixture is the state the review asked to see end to end: a task created // after the cutover with no turns, and a migrated task wi... |
| `control-plane/internal/api/work_test.go · workFixture` | 1줄 | // A migrated task waiting on the person. |
| `control-plane/internal/api/work_test.go · page` | 4줄 | // AC-N9: the agreed model has to survive the whole path out to the app. |
| `control-plane/internal/api/work_test.go · TestWorkTasks_CarryTheAgreedModel` | 1줄 | // A task with no turns is the ordinary case and is served, not an error. |
| `control-plane/internal/api/work_test.go · TestWorkTasks_CarryTheAgreedModel` | 2줄 | // A migrated task that never recorded a description says so with null // rather than an empty string pretending to be the answer. |
| `control-plane/internal/api/work_test.go · TestWorkTasks_CarryTheAgreedModel` | 1줄 | // Every field of a turn reaches the app, in the order the turns happened. |
| `control-plane/internal/api/work_test.go · TestWorkTurns_CarryEveryAgreedField` | 2줄 | // Where a turn came from reaches the app, so a migrated exchange is not // shown as if the session had written it here. |
| `control-plane/internal/api/work_test.go · TestWorkTurns_CarryEveryAgreedField` | 1줄 | // open=true is the parent's queue: the finished turn drops out. |
| `control-plane/internal/api/work_test.go · TestWorkTurns_CarryEveryAgreedField` | 1줄 | // The keyset cursor pages without repeating or skipping a turn. |
| `control-plane/internal/api/work_test.go · TestWorkTurns_CarryEveryAgreedField` | 3줄 | // A task with no turns yet answers an empty page; a task the slot does not have // is not found. |
| `control-plane/internal/api/work_test.go · TestWorkTurns_EmptyIsNotTheSameAsUnknown` | 4줄 | // Scope and shape refusals: a page size out of range is refused rather than // clamped, a status outside the domain is refused rather th... |
| `control-plane/internal/api/work_test.go · TestWorkRoutes_RefusalsAndScope` | 1줄 | // status filters that are in the domain are answered. |
| `control-plane/internal/api/work_test.go · TestWorkRoutes_RefusalsAndScope` | 1줄 | // The retired `blocked` is refused like any word outside the domain. |
| `control-plane/internal/api/work_test.go · TestWorkRoutes_RefusalsAndScope` | 1줄 | // session_id="none" is how a caller asks for the unassigned ones. |
| `control-plane/internal/api/work_test.go · TestWorkRoutes_RefusalsAndScope` | 1줄 | // A session of a type that keeps no work records. |
| `control-plane/internal/api/work_test.go · TestWorkRoutes_RefusalsAndScope` | 1줄 | // Reading the work records is passive: it never became a write. |
| `control-plane/internal/api/work_test.go · TestWorkRoutes_RefusalsAndScope` | 4줄 | // before_turn_id reads the same record from the other end, which is what a // screen that puts the latest exchange on top needs: its fir... |
| `control-plane/internal/api/work_test.go · TestWorkTurns_NewestFirstPagesBackwardsWithoutWalkingTheRecord` | 3줄 | // No bound at all is "from the newest turn" — the one call a screen makes // when it has no cursor yet. |
| `control-plane/internal/api/work_test.go · TestWorkTurns_NewestFirstPagesBackwardsWithoutWalkingTheRecord` | 2줄 | // One at a time: the cursor is the page's *oldest* id and continues // backwards, so the pages read 2 then 1 and the last page offers no... |
| `control-plane/internal/api/work_test.go · TestWorkTurns_NewestFirstPagesBackwardsWithoutWalkingTheRecord` | 3줄 | // The default is unchanged: without the parameter the page is oldest first // and says nothing about order, which is what a parent foldi... |
| `control-plane/internal/api/work_test.go · TestWorkTurns_NewestFirstPagesBackwardsWithoutWalkingTheRecord` | 1줄 | // open=true still narrows a newest-first page to the parent's queue. |
| `control-plane/internal/api/work_test.go · TestWorkTurns_NewestFirstPagesBackwardsWithoutWalkingTheRecord` | 2줄 | // Naming both ends is refused rather than resolved, and a negative bound // is refused the way the forward one is. |
| `control-plane/internal/observability/metrics_test.go · (파일 앞)` | 4줄 | // TestUnknownLabelsFoldInsteadOfOpeningSeries is the property the package // exists to guarantee. |
| `control-plane/internal/observability/metrics_test.go · TestUnknownLabelsFoldInsteadOfOpeningSeries` | 2줄 | // TestKnownLabelsStayDistinct is the other half: folding must not swallow the // vocabulary the dashboards actually read. |
| `control-plane/internal/observability/metrics_test.go · TestKnownLabelsStayDistinct` | 2줄 | // TestZeroValuesAreNotRecorded keeps the exposition free of observations that // say nothing: a reclaim of no pods is not an event. |
| `control-plane/internal/observability/metrics_test.go · TestZeroValuesAreNotRecorded` | 2줄 | // TestNilRegistryIsUsable lets a caller wire the service without deciding to // expose anything, which is the default in main. |
| `control-plane/internal/repoaccess/stored_format_test.go · (파일 앞)` | 7줄 | // Constraint C2 (docs/constraints.md): the allow list an earlier image wrote is // still read by this one. |
| `control-plane/internal/service/create_detached_test.go · (파일 앞)` | 2줄 | // ctxHonouringOrchestrator fails a Start whose context is already done, the // way the real orchestrator's waitReady does — and then rec... |
| `control-plane/internal/service/create_detached_test.go · Start` | 3줄 | // A caller that goes away mid-create (a proxy timing the request out while the // pod waits for a node) must not abort provisioning: the... |
| `control-plane/internal/service/create_detached_test.go · RestoreInto` | 3줄 | // The same holds for a restore: a caller that gives up while the restore pod // waits for an image or a node must not reclaim it. |
| `control-plane/internal/service/create_detached_test.go · TestRestoreOutlivesTheCallersContext` | 3줄 | // An on-demand snapshot is no different: a caller that gives up while the // agent drains its turns and streams a large archive must not... |
| `control-plane/internal/service/lost_pod_recover_test.go · (파일 앞)` | 3줄 | // unreadablePodOrchestrator answers Gone with an error — an RBAC denial, an // unreachable API server, a timeout — so a test can tell "t... |
| `control-plane/internal/service/lost_pod_recover_test.go · Gone` | 3줄 | // strandedFixture is a session that holds a committed snapshot in its manifest // and a live record whose workload pod has since disappe... |
| `control-plane/internal/service/lost_pod_recover_test.go · newStrandedSession` | 2줄 | // The node is reclaimed: the pod goes without the control plane being told, // so the record still names it and still says active. |
| `control-plane/internal/service/lost_pod_recover_test.go · newStrandedSession` | 4줄 | // AC-C5/AC-B4: a session stranded by a lost pod comes back under its own id. |
| `control-plane/internal/service/lost_pod_recover_test.go · TestRecoverReinstatesASessionStrandedByAGonePod` | 2줄 | // A session that is still running is not stranded: recovering its id would // destroy a live session, so it stays refused as already exi... |
| `control-plane/internal/service/lost_pod_recover_test.go · TestRecoverRefusesASessionWhosePodStillRuns` | 3줄 | // A pod whose existence cannot be read is not a gone pod. |
| `control-plane/internal/service/lost_pod_recover_test.go · TestRecoverRefusesWhenPodExistenceIsUnreadable` | 3줄 | // Recovery reinstates in place only over a record it owns. |
| `control-plane/internal/service/lost_pod_recover_test.go · TestRecoverRefusesToReinstateOverAnotherTenantsRecord` | 3줄 | // Two clients recovering the same stranded id must not both restore it: the // session lock serialises them, so one wins and the other i... |
| `control-plane/internal/service/lost_pod_recover_test.go · wg` | 3줄 | // newWedgedPreparingSession leaves a session holding a durable preparing // transaction whose source pod has disappeared, and whose abor... |
| `control-plane/internal/service/lost_pod_recover_test.go · generation` | 4줄 | // AC-C5: a prepare interrupted by the loss of its source pod must not wedge the // session. |
| `control-plane/internal/service/lost_pod_recover_test.go · TestPreparingSnapshotWhoseSourcePodIsGoneIsCleared` | 3줄 | // The same abort failure against a pod that is still there is a real failure: // the transaction stays, so a reachable pod is never left... |
| `control-plane/internal/service/lost_pod_recover_test.go · TestPreparingAbortFailureIsKeptWhenTheSourcePodStillRuns` | 2줄 | // Nor may an unreadable pod state clear a prepare: a denial or a timeout is not // evidence the pod is gone, so the transaction and the... |
| `control-plane/internal/service/lost_pod_recover_test.go · TestPreparingAbortFailureIsKeptWhenPodStateIsUnreadable` | 3줄 | // newLostPodRecoverService builds a service whose agent calls always fail, so a // read reaches the lost-pod handling, with manifests an... |
| `control-plane/internal/service/lost_pod_recover_test.go · newLostPodRecoverService` | 5줄 | // AC-C5/AC-B5/AC-B4: with no automatic archive to adopt, a lost pod still // clears the record — nothing is being served under it and it... |
| `control-plane/internal/service/lost_pod_recover_test.go · TestLostPodWithACommittedSnapshotIsRecoverableAfterCleanup` | 3줄 | // A recovery with nothing to recover from must not consume what is left. |
| `control-plane/internal/service/lost_pod_recover_test.go · TestRecoverAStrandedSessionWithNoArchiveKeepsTheRecord` | 2줄 | // A refused admission is a failed recovery: the stranded record stays exactly // as it was, so a rejected attempt costs the session noth... |
| `control-plane/internal/service/monitor_round.go · (파일 앞)` | 7줄 | // Reading and switching the monitor's regular round (AC-P5). |
| `control-plane/internal/service/monitor_round.go · (파일 앞)` | 4줄 | // monitorRoundAgent is the capability behind the round. |
| `control-plane/internal/service/monitor_round.go · monitorRoundAgent` | 2줄 | // WorkMonitorRound reads whether the session's regular monitoring round is on, // how often it runs and when it next runs. |
| `control-plane/internal/service/monitor_round.go · WorkMonitorRound` | 5줄 | // SetWorkMonitorRound turns the round on at an interval, or off. |
| `control-plane/internal/session/lane_test.go · (파일 앞)` | 4줄 | // AC-N11: a request that does not mention lanes is about the person's chat, and // anything that is not a lane is refused rather than de... |
| `control-plane/internal/session/lane_test.go · TestNormalizeLane` | 2줄 | // IsDefault is what decides whether a call takes the path it took before the // pair existed, so the empty lane and the parent lane have... |
| `control-plane/internal/session/questions.go · (파일 앞)` | 3줄 | // A claude-code turn's AskUserQuestion, waiting for a person's answer while // the turn runs (docs/prd/claude-code-workload.md AC-E2, 「턴... |
| `control-plane/internal/session/questions.go · (파일 앞)` | 1줄 | // QuestionOption is one choice the model offered. |
| `control-plane/internal/session/questions.go · QuestionOption` | 1줄 | // Question is one question of an AskUserQuestion call. |
| `control-plane/internal/session/questions.go · Question` | 3줄 | // PendingQuestion is one AskUserQuestion call the running turn waits on. |
| `control-plane/internal/session/questions.go · PendingQuestion` | 2줄 | // ErrQuestionNotFound is a question that is not waiting: never asked, already // answered, or closed with its turn. |
| `control-plane/internal/session/stored_format_test.go · (파일 앞)` | 5줄 | // Constraint C2 (docs/constraints.md): a manifest an earlier image wrote to S3 // is still read by this one, so a session it froze can s... |
| `control-plane/internal/session/stored_format_test.go · id` | 1줄 | // Written by main 83268d2's ManifestFor and PutManifest encoding. |
| `control-plane/internal/session/stored_format_test.go · id` | 2줄 | // The same manifest as an image before MemoryMultiplier wrote it: // doubleMemory: true meant tier 2. |
| `control-plane/internal/session/stored_format_test.go · id` | 2줄 | // The archive key is part of every stored checkpoint ref and manifest: a // session frozen under this key must be found under it again (... |
| `control-plane/internal/session/tool_approvals.go · (파일 앞)` | 5줄 | // A claude-code turn's tool calls, decided one by one by the session owner // while the turn runs (docs/prd/claude-code-workload.md AC-E... |
| `control-plane/internal/session/tool_approvals.go · (파일 앞)` | 4줄 | // PendingToolApproval is one tool call the running turn waits on. |
| `control-plane/internal/session/tool_approvals.go · PendingToolApproval` | 2줄 | // ArgsHash names this exact call — a sha256 over the tool and the // arguments the model asked for. |
| `control-plane/internal/session/tool_approvals.go · PendingToolApproval` | 2줄 | // ToolUseID is the SDK's own id for the call, for a reader matching it // against the turn's output. |
| `control-plane/internal/session/tool_approvals.go · PendingToolApproval` | 1줄 | // Epoch names the run of the session that put the call up. |
| `control-plane/internal/session/tool_approvals.go · PendingToolApproval` | 2줄 | // ToolApprovalPage is what the session owner reads: the run's epoch and the // calls waiting in it, oldest first. |
| `control-plane/internal/session/tool_approvals.go · ToolApprovalPage` | 3줄 | // Tool approval decisions. |
| `control-plane/internal/session/tool_approvals.go · ToolApprovalPage` | 3줄 | // ToolApprovalDecision is one decision on one call. |
| `control-plane/internal/session/tool_approvals.go · ToolApprovalDecision` | 2줄 | // DecidedBy is who the control plane saw take the decision, kept in the // session's record. |
| `control-plane/internal/session/tool_approvals.go · ToolApprovalDecision` | 2줄 | // Valid reports whether the decision names a decision and the call it was // taken on. |
| `control-plane/internal/session/tool_approvals.go · Valid` | 2줄 | // WriteOptions is what the caller chose for the one turn a write queues // (AC-E2). |
| `control-plane/internal/session/tool_approvals.go · WriteOptions` | 3줄 | // ToolApprovals asks for every tool call of the turn that the platform // policy allows to wait for the session owner's decision. |
| `control-plane/internal/session/tool_approvals.go · WriteOptions` | 3줄 | // Lane is which conversation of a manager pod this write is for (AC-N11). |
| `control-plane/internal/session/tool_approvals.go · WriteOptions` | 2줄 | // TurnKey is the caller's own name for the turn (AC-C3). |
| `control-plane/internal/session/tool_approvals.go · WriteOptions` | 5줄 | // Attachments are the digests of images already uploaded to this session // that this turn shows the model (AC-J5). |
| `control-plane/internal/session/tool_approvals.go · WriteOptions` | 2줄 | // ErrToolApprovalNotFound is a call that is not waiting: never asked, // already decided, closed with its turn, or past its window. |
| `control-plane/internal/session/tool_approvals.go · WriteOptions` | 3줄 | // ErrToolApprovalStale is a decision taken on another call or on another // run of the session — the call the owner read is not the one... |
| `control-plane/internal/session/tool_approvals.go · WriteOptions` | 2줄 | // ErrToolApprovalsUnsupported is a write asking for the owner's decision // on a workload that cannot put its tool calls to a person. |
| `control-plane/internal/session/turn_public_event_test.go · (파일 앞)` | 8줄 | // The seam between the pod and this module. |
| `control-plane/internal/session/turn_public_event_test.go · page` | 3줄 | // A turn the pod never recorded arrives as not collected with no list. |
| `control-plane/internal/session/turn_public_event_test.go · answer` | 4줄 | // What leaves this module for a reader outside the session. |
| `control-plane/internal/session/turn_public_event_test.go · TestTheRelayedEventShapeHasNoRoomForWhatIsWithheld` | 2줄 | // No field for arguments, results or a failure message. |
| `control-plane/internal/session/work_monitor.go · (파일 앞)` | 14줄 | // Where the monitor lane stands, as it leaves the control plane (AC-N16). |
| `control-plane/internal/session/work_monitor.go · (파일 앞)` | 4줄 | // WorkMonitorView is the whole answer. |
| `control-plane/internal/session/work_monitor.go · WorkMonitorView` | 4줄 | // WorkMonitorLane is the lane's own answer about itself. |
| `control-plane/internal/session/work_monitor.go · WorkMonitorLane` | 4줄 | // Epoch is the run of the lane this answer is about. |
| `control-plane/internal/session/work_monitor.go · WorkMonitorLane` | 2줄 | // Working is a lane that would not start a new prompt immediately: running // a turn, holding one queued, or held by a checkpoint or a r... |
| `control-plane/internal/session/work_monitor.go · WorkMonitorLane` | 2줄 | // Finished is how many turns this run has completed. |
| `control-plane/internal/session/work_monitor.go · WorkMonitorLane` | 4줄 | // WorkMonitorActivity is what this run of the lane has been doing — the // volatile half. |
| `control-plane/internal/session/work_monitor.go · WorkMonitorActivity` | 3줄 | // Scope is always WorkMonitorActivityScope. |
| `control-plane/internal/session/work_monitor.go · WorkMonitorActivity` | 6줄 | // WorkMonitorTurn is one prompt of this run of the lane: what became of it, not // what it said. |
| `control-plane/internal/session/work_monitor.go · WorkMonitorTurn` | 2줄 | // Seq is the turn in the lane's conversation, so a reader of this and a // reader of that conversation are talking about the same turn. |
| `control-plane/internal/session/work_monitor.go · WorkMonitorTurn` | 3줄 | // Status is the turn's end status and is absent until it has ended. |
| `control-plane/internal/session/work_monitor.go · WorkMonitorTurn` | 2줄 | // WorkMonitorActivityScope is Scope's one value — the lane's current run and // nothing before it. |
| `control-plane/internal/session/work_monitor_round.go · (파일 앞)` | 12줄 | // The monitor's regular round as its owner sees and switches it (AC-P5). |
| `control-plane/internal/session/work_monitor_round.go · (파일 앞)` | 1줄 | // WorkMonitorRound is the whole answer about the standing round. |
| `control-plane/internal/session/work_monitor_round.go · WorkMonitorRound` | 4줄 | // Paired is whether the session has a monitoring lane at all. |
| `control-plane/internal/session/work_monitor_round.go · WorkMonitorRound` | 2줄 | // ID is the schedule the round is, so this answer and the lane's own // schedule list are visibly about one thing. |
| `control-plane/internal/session/work_monitor_round.go · WorkMonitorRound` | 2줄 | // Running is a round in flight at this moment, which is not what Enabled // means — an enabled round is usually between runs. |
| `control-plane/internal/session/work_monitor_round.go · WorkMonitorRound` | 2줄 | // Runs counts the rounds this schedule has started. |
| `control-plane/internal/session/work_monitor_round.go · WorkMonitorRound` | 3줄 | // WorkMonitorRoundSwitch turns the round on or off. |
| `control-plane/internal/session/workload_catalog.go · (파일 앞)` | 1줄 | // InputMode is how a client drives a session of a given workload type. |
| `control-plane/internal/session/workload_catalog.go · InputMode` | 2줄 | // InputModeTerminal — keystrokes go to a PTY and the output is a terminal // screen (shell). |
| `control-plane/internal/session/workload_catalog.go · InputMode` | 2줄 | // InputModePrompt — whole prompts are queued to a one-shot agent and the // output is the agent's projected text stream. |
| `control-plane/internal/session/workload_catalog.go · InputMode` | 4줄 | // WorkloadTypeInfo is the public, non-sensitive description of a workload type // that clients render a type picker from and validate cr... |
| `control-plane/internal/session/workload_catalog.go · WorkloadTypeInfo` | 2줄 | // TakesModel mirrors NormalizeModel: true exactly when a create request may // carry a model for this type. |
| `control-plane/internal/session/workload_catalog.go · WorkloadTypeInfo` | 2줄 | // TakesPlugins mirrors NormalizePlugins: true exactly when a create request // may carry plugins for this type (AC-L1). |
| `control-plane/internal/session/workload_catalog.go · WorkloadTypeInfo` | 2줄 | // ReasoningEfforts lists the efforts a create request may name for this // type, in display order (AC-E8). |
| `control-plane/internal/session/workload_catalog.go · WorkloadTypeInfo` | 4줄 | // ApprovalGate mirrors HasApprovalGate: true exactly when sessions of this // type run behind the approval gate (docs/prd/approval-gate.... |
| `control-plane/internal/session/workload_catalog.go · WorkloadTypeInfo` | 4줄 | // workloadTypeCatalog lists every valid type once, in display order. |
| `control-plane/internal/session/workload_catalog.go · workloadTypeCatalog` | 1줄 | // Claude Code's --effort levels offered by the platform. |
| `control-plane/internal/session/workload_catalog.go · workloadTypeCatalog` | 1줄 | // The Codex SDK's modelReasoningEffort values the platform offers. |
| `control-plane/internal/session/workload_catalog.go · workloadTypeCatalog` | 1줄 | // WorkloadTypes returns the catalog in display order. |
| `control-plane/test/drop_orchestrator_test.go · (파일 앞)` | 1줄 | //go:build integration |
| `control-plane/test/drop_orchestrator_test.go · (파일 앞)` | 1줄 | // drop 파일 전달이 켜졌을 때의 헬퍼 파드 모양(docs/prd/drop-file-share.md AC-I2). |
| `control-plane/test/drop_orchestrator_test.go · TestDrop_SessionMCPAloneHoldsTheDropToken` | 1줄 | // drop 은 헬퍼 파드가 나가는 곳이라 워크로드 파드의 경계는 움직이지 않는다(AC-F2 그대로). |


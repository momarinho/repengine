import 'package:meta/meta.dart';

import '../models/graph_models.dart';
import '../models/progression_state.dart';
import '../models/workflow.dart';
import '../models/workout_session.dart';

@immutable
class SyncPullResponse {
  final List<Workflow> updatedWorkflows;
  final List<int> deletedWorkflowIds;
  final List<ProgressionState> progressionStates;
  final List<WorkoutSession> sessions;
  final Map<int, List<ResolvedWorkoutDay>> resolvedDaysByWorkflow;
  final Map<int, GraphState> graphStatesByWorkflow;
  final DateTime serverTimestamp;

  const SyncPullResponse({
    this.updatedWorkflows = const [],
    this.deletedWorkflowIds = const [],
    this.progressionStates = const [],
    this.sessions = const [],
    this.resolvedDaysByWorkflow = const {},
    this.graphStatesByWorkflow = const {},
    required this.serverTimestamp,
  });

  Map<String, dynamic> toJson() => {
    'updated_workflows': updatedWorkflows.map((w) => w.toJson()).toList(),
    'deleted_workflow_ids': deletedWorkflowIds,
    if (progressionStates.isNotEmpty)
      'progression_states': progressionStates.map((p) => p.toJson()).toList(),
    if (sessions.isNotEmpty)
      'sessions': sessions.map((s) => s.toJson()).toList(),
    if (resolvedDaysByWorkflow.isNotEmpty)
      'resolved_days_by_workflow': resolvedDaysByWorkflow.map(
        (k, v) => MapEntry(k.toString(), v.map((d) => d.toJson()).toList()),
      ),
    if (graphStatesByWorkflow.isNotEmpty)
      'graph_states_by_workflow': graphStatesByWorkflow.map(
        (k, v) => MapEntry(k.toString(), v.toJson()),
      ),
    'server_timestamp': serverTimestamp.toIso8601String(),
  };

  factory SyncPullResponse.fromJson(Map<String, dynamic> json) {
    final rawResolved =
        json['resolved_days_by_workflow'] as Map<String, dynamic>? ?? const {};
    final resolvedMap = <int, List<ResolvedWorkoutDay>>{};
    for (final entry in rawResolved.entries) {
      final wfId = int.tryParse(entry.key);
      if (wfId != null && entry.value is List<dynamic>) {
        resolvedMap[wfId] = (entry.value as List<dynamic>)
            .whereType<Map<String, dynamic>>()
            .map(ResolvedWorkoutDay.fromJson)
            .toList();
      }
    }

    final rawGraphStates =
        json['graph_states_by_workflow'] as Map<String, dynamic>? ?? const {};
    final graphStatesMap = <int, GraphState>{};
    for (final entry in rawGraphStates.entries) {
      final wfId = int.tryParse(entry.key);
      if (wfId != null && entry.value is Map<String, dynamic>) {
        graphStatesMap[wfId] =
            GraphState.fromJson(entry.value as Map<String, dynamic>);
      }
    }

    return SyncPullResponse(
      updatedWorkflows:
          (json['updated_workflows'] as List<dynamic>?)
              ?.map((e) => Workflow.fromJson(e as Map<String, dynamic>))
              .toList() ??
          const [],
      deletedWorkflowIds:
          (json['deleted_workflow_ids'] as List<dynamic>?)
              ?.map((e) => e as int)
              .toList() ??
          const [],
      progressionStates:
          (json['progression_states'] as List<dynamic>?)
              ?.map((e) => ProgressionState.fromJson(e as Map<String, dynamic>))
              .toList() ??
          const [],
      sessions:
          (json['sessions'] as List<dynamic>?)
              ?.map((e) => WorkoutSession.fromJson(e as Map<String, dynamic>))
              .toList() ??
          const [],
      resolvedDaysByWorkflow: resolvedMap,
      graphStatesByWorkflow: graphStatesMap,
      serverTimestamp: DateTime.parse(json['server_timestamp'] as String),
    );
  }
}

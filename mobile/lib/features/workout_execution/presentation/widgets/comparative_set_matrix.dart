import 'package:flutter/material.dart';

import '../../../../core/database/app_database.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';

/// Compact Strong/Hevy-inspired comparative table showing Set, Previous session,
/// today's Target, and Logged / Current status at a glance.
class ComparativeSetMatrix extends StatelessWidget {
  final int totalSets;
  final List<WorkoutSetLogData> completedLogs;
  final List<WorkoutSetLogData> previousLogs;
  final String targetReps;
  final String targetLoadLabel;
  final bool isTimed;
  final String formattedDuration;

  const ComparativeSetMatrix({
    super.key,
    required this.totalSets,
    required this.completedLogs,
    this.previousLogs = const [],
    required this.targetReps,
    required this.targetLoadLabel,
    this.isTimed = false,
    this.formattedDuration = '00:00',
  });

  String _cleanLoadNum(String raw) {
    final stripped = raw.replaceAll(' kg', '').trim();
    if (stripped.isEmpty) return '';
    if (stripped.contains('/')) {
      return stripped.split('/').map((p) {
        final d = double.tryParse(p.trim());
        if (d == null) return p.trim();
        return d % 1 == 0 ? d.toInt().toString() : d.toStringAsFixed(1);
      }).join('/');
    }
    final d = double.tryParse(stripped);
    if (d == null) return stripped;
    return d % 1 == 0 ? d.toInt().toString() : d.toStringAsFixed(1);
  }

  String _formatPrev(WorkoutSetLogData? prev) {
    if (prev == null) return '—';
    if (isTimed) return prev.actualReps.isNotEmpty ? prev.actualReps : '—';
    final reps = prev.actualReps.isNotEmpty ? prev.actualReps : prev.prescribedReps;
    final load = prev.actualLoad.isNotEmpty ? prev.actualLoad : prev.prescribedLoad;
    final cleanLoad = _cleanLoadNum(load);
    if (cleanLoad.isEmpty || cleanLoad == '0') {
      return '$reps × BW';
    }
    return '$reps × $cleanLoad';
  }

  String _formatTarget() {
    if (isTimed) return formattedDuration;
    final cleanLoad = _cleanLoadNum(targetLoadLabel);
    if (cleanLoad.isEmpty || cleanLoad == '0') {
      return '$targetReps × BW';
    }
    return '$targetReps × $cleanLoad';
  }

  String _formatDone(WorkoutSetLogData log) {
    if (isTimed) return log.actualReps;
    final cleanLoad = _cleanLoadNum(log.actualLoad);
    if (cleanLoad.isEmpty || cleanLoad == '0') {
      return '${log.actualReps} × BW';
    }
    return '${log.actualReps} × $cleanLoad';
  }

  @override
  Widget build(BuildContext context) {
    final rowCount = completedLogs.length >= totalSets
        ? completedLogs.length
        : totalSets;
    final targetSummary = _formatTarget();

    return Container(
      decoration: BoxDecoration(
        color: AppColors.surfaceContainerLow,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: AppColors.surfaceContainerHighest),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          // Header
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
            child: Row(
              children: [
                SizedBox(
                  width: 34,
                  child: Text(
                    'SET',
                    style: AppTypography.labelSmall.copyWith(
                      fontSize: 10,
                      letterSpacing: 0.8,
                      color: AppColors.outline,
                    ),
                  ),
                ),
                Expanded(
                  child: Text(
                    'PREVIOUS',
                    textAlign: TextAlign.center,
                    style: AppTypography.labelSmall.copyWith(
                      fontSize: 10,
                      letterSpacing: 0.8,
                      color: AppColors.outline,
                    ),
                  ),
                ),
                Expanded(
                  child: Text(
                    'TARGET',
                    textAlign: TextAlign.center,
                    style: AppTypography.labelSmall.copyWith(
                      fontSize: 10,
                      letterSpacing: 0.8,
                      color: AppColors.outline,
                    ),
                  ),
                ),
                Expanded(
                  child: Text(
                    'DONE',
                    textAlign: TextAlign.right,
                    style: AppTypography.labelSmall.copyWith(
                      fontSize: 10,
                      letterSpacing: 0.8,
                      color: AppColors.outline,
                    ),
                  ),
                ),
              ],
            ),
          ),
          const Divider(height: 1, color: AppColors.surfaceContainerHighest),
          // Rows
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 6),
            child: Column(
              children: List.generate(rowCount, (index) {
                final setNum = index + 1;
                final isCompleted = index < completedLogs.length;
                final isCurrent = index == completedLogs.length;
                final log = isCompleted ? completedLogs[index] : null;
                final prevLog =
                    index < previousLogs.length ? previousLogs[index] : null;

                return Container(
                  margin: const EdgeInsets.symmetric(vertical: 2),
                  padding: const EdgeInsets.symmetric(
                    horizontal: 8,
                    vertical: 9,
                  ),
                  decoration: BoxDecoration(
                    color: isCurrent
                        ? AppColors.primary.withValues(alpha: 0.14)
                        : Colors.transparent,
                    borderRadius: BorderRadius.circular(11),
                    border: isCurrent
                        ? Border.all(
                            color: AppColors.primary.withValues(alpha: 0.55),
                          )
                        : null,
                  ),
                  child: Row(
                    children: [
                      // Set badge
                      SizedBox(
                        width: 28,
                        child: isCompleted
                            ? Container(
                                width: 22,
                                height: 22,
                                decoration: BoxDecoration(
                                  color: AppColors.primary.withValues(
                                    alpha: 0.2,
                                  ),
                                  borderRadius: BorderRadius.circular(6),
                                ),
                                child: const Icon(
                                  Icons.check_rounded,
                                  size: 14,
                                  color: AppColors.primary,
                                ),
                              )
                            : isCurrent
                                ? Container(
                                    width: 22,
                                    height: 22,
                                    decoration: BoxDecoration(
                                      color: AppColors.primary,
                                      borderRadius: BorderRadius.circular(6),
                                    ),
                                    child: Center(
                                      child: Text(
                                        '$setNum',
                                        style: const TextStyle(
                                          fontSize: 11,
                                          fontWeight: FontWeight.w800,
                                          color: AppColors.onPrimary,
                                        ),
                                      ),
                                    ),
                                  )
                                : Center(
                                    child: Text(
                                      '$setNum',
                                      style: TextStyle(
                                        fontSize: 12,
                                        fontWeight: FontWeight.w600,
                                        color: AppColors.outline.withValues(
                                          alpha: 0.65,
                                        ),
                                      ),
                                    ),
                                  ),
                      ),

                      // Previous
                      Expanded(
                        child: Text(
                          _formatPrev(prevLog),
                          textAlign: TextAlign.center,
                          style: AppTypography.bodyMedium.copyWith(
                            fontSize: 12,
                            color: isCompleted || isCurrent
                                ? AppColors.onSurfaceVariant
                                : AppColors.outline.withValues(alpha: 0.55),
                          ),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),

                      // Target
                      Expanded(
                        child: Text(
                          targetSummary,
                          textAlign: TextAlign.center,
                          style: AppTypography.bodyMedium.copyWith(
                            fontSize: 12,
                            color: isCompleted || isCurrent
                                ? AppColors.onSurface
                                : AppColors.outline.withValues(alpha: 0.55),
                            fontWeight: isCurrent
                                ? FontWeight.w600
                                : FontWeight.w400,
                          ),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),

                      // Done / Status
                      Expanded(
                        child: Align(
                          alignment: Alignment.centerRight,
                          child: isCompleted && log != null
                              ? Text(
                                  '${_formatDone(log)} ✓',
                                  style: const TextStyle(
                                    fontSize: 12,
                                    fontWeight: FontWeight.w700,
                                    color: AppColors.primary,
                                  ),
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                )
                              : isCurrent
                                  ? Container(
                                      padding: const EdgeInsets.symmetric(
                                        horizontal: 8,
                                        vertical: 3,
                                      ),
                                      decoration: BoxDecoration(
                                        color: AppColors.primary,
                                        borderRadius: BorderRadius.circular(6),
                                      ),
                                      child: const Text(
                                        'Current',
                                        style: TextStyle(
                                          fontSize: 10,
                                          fontWeight: FontWeight.w800,
                                          color: AppColors.onPrimary,
                                        ),
                                      ),
                                    )
                                  : Text(
                                      '—',
                                      style: TextStyle(
                                        fontSize: 12,
                                        color: AppColors.outline.withValues(
                                          alpha: 0.5,
                                        ),
                                      ),
                                    ),
                        ),
                      ),
                    ],
                  ),
                );
              }),
            ),
          ),
        ],
      ),
    );
  }
}

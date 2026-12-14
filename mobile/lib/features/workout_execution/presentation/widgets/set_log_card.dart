import 'package:flutter/material.dart';
import 'package:repengine_core/repengine_core.dart';
import '../../../../core/database/app_database.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';

class SetLogCard extends StatelessWidget {
  final WorkoutSetLogData log;

  const SetLogCard({super.key, required this.log});

  bool get _isTimed =>
      log.nodeTypeSlug == 'exercise_timed' || log.actualReps.trim().endsWith('s');

  @override
  Widget build(BuildContext context) {
    final cleanLoad = log.actualLoad.replaceAll(RegExp(r'\s*kg$', caseSensitive: false), '').trim();
    final actualLoadNum = double.tryParse(cleanLoad) ?? 0.0;
    final actualRepsNum = int.tryParse(log.actualReps.trim()) ?? 0;
    final actualRpeNum = double.tryParse(log.actualRpe);

    final oneRmResult = (!_isTimed && actualLoadNum > 0 && actualRepsNum > 0)
        ? OneRepMaxCalculator.calculate(
            exerciseName: log.nodeTypeSlug,
            load: actualLoadNum,
            reps: actualRepsNum,
            rpe: actualRpeNum,
          )
        : null;

    final primaryText = _isTimed
        ? 'Duration: ${log.actualReps}'
        : '$cleanLoad kg × ${log.actualReps} reps';

    return Container(
      margin: const EdgeInsets.only(bottom: 6),
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainer,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: AppColors.outlineVariant.withValues(alpha: 0.5)),
      ),
      child: Row(
        children: [
          Container(
            width: 32,
            height: 32,
            decoration: BoxDecoration(
              color: AppColors.surfaceContainerHigh,
              borderRadius: BorderRadius.circular(8),
              border: Border.all(color: AppColors.outlineVariant.withValues(alpha: 0.3)),
            ),
            child: Center(
              child: Text(
                '#${log.setIndex}',
                style: AppTypography.labelLarge.copyWith(
                  fontSize: 12,
                  fontWeight: FontWeight.bold,
                  color: AppColors.onSurface,
                ),
              ),
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  primaryText,
                  style: AppTypography.titleMedium.copyWith(
                    fontSize: 15,
                    fontWeight: FontWeight.bold,
                    color: AppColors.onSurface,
                  ),
                ),
                if (oneRmResult != null || (log.actualRpe.isNotEmpty && !_isTimed)) ...[
                  const SizedBox(height: 3),
                  Row(
                    children: [
                      if (oneRmResult != null) ...[
                        Container(
                          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                          decoration: BoxDecoration(
                            color: AppColors.primaryContainer.withValues(alpha: 0.15),
                            borderRadius: BorderRadius.circular(6),
                          ),
                          child: Text(
                            '1RM: ${oneRmResult.consensus1RM.toStringAsFixed(1)} kg',
                            style: AppTypography.labelSmall.copyWith(
                              color: AppColors.primary,
                              fontSize: 10,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ),
                      ],
                      if (log.actualRpe.isNotEmpty && !_isTimed) ...[
                        if (oneRmResult != null) const SizedBox(width: 6),
                        Text(
                          '${oneRmResult != null ? '• ' : ''}RPE ${log.actualRpe}',
                          style: AppTypography.labelSmall.copyWith(
                            color: AppColors.onSurfaceVariant,
                            fontSize: 11,
                          ),
                        ),
                      ],
                    ],
                  ),
                ],
              ],
            ),
          ),
          Container(
            padding: const EdgeInsets.all(5),
            decoration: BoxDecoration(
              color: AppColors.success.withValues(alpha: 0.14),
              shape: BoxShape.circle,
              border: Border.all(color: AppColors.success.withValues(alpha: 0.3)),
            ),
            child: const Icon(
              Icons.check,
              size: 16,
              color: AppColors.success,
            ),
          ),
        ],
      ),
    );
  }
}

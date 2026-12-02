import 'package:flutter/material.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../domain/exercise_demos.dart';
import '../../domain/routine_model.dart';

class ExerciseDemoSheet extends StatefulWidget {
  final List<ResolvedExerciseDemo> demos;

  const ExerciseDemoSheet({super.key, required this.demos});

  static Future<void> showForExercise(
    BuildContext context,
    RoutineExercise exercise,
  ) {
    final demos = resolveRoutineExerciseDemos(exercise);
    return showModalBottomSheet(
      context: context,
      isScrollControlled: true,
      backgroundColor: AppColors.surfaceContainerHigh,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      ),
      builder: (_) => ExerciseDemoSheet(demos: demos),
    );
  }

  @override
  State<ExerciseDemoSheet> createState() => _ExerciseDemoSheetState();
}

class _ExerciseDemoSheetState extends State<ExerciseDemoSheet> {
  int _selectedDemoIdx = 0;
  int _selectedFrameIdx = 0;

  @override
  Widget build(BuildContext context) {
    final current = widget.demos[_selectedDemoIdx];
    final demo = current.demo;
    final frames = demo?.images ?? const <ExerciseDemoFrame>[];
    final activeFrame =
        frames.isNotEmpty ? frames[_selectedFrameIdx.clamp(0, frames.length - 1)] : null;

    return DraggableScrollableSheet(
      expand: false,
      initialChildSize: 0.76,
      minChildSize: 0.5,
      maxChildSize: 0.94,
      builder: (context, scrollController) {
        return SingleChildScrollView(
          controller: scrollController,
          padding: const EdgeInsets.fromLTRB(20, 14, 20, 28),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // Drag handle
              Center(
                child: Container(
                  width: 36,
                  height: 4,
                  margin: const EdgeInsets.only(bottom: 14),
                  decoration: BoxDecoration(
                    color: AppColors.outlineVariant,
                    borderRadius: BorderRadius.circular(2),
                  ),
                ),
              ),

              // Header
              Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          current.displayName,
                          style: AppTypography.titleLarge,
                        ),
                        if (demo != null && demo.difficulty != null) ...[
                          const SizedBox(height: 2),
                          Text(
                            'Level: ${demo.difficulty![0].toUpperCase()}${demo.difficulty!.substring(1)}',
                            style: AppTypography.labelSmall.copyWith(
                              color: AppColors.onSurfaceVariant,
                            ),
                          ),
                        ],
                      ],
                    ),
                  ),
                  IconButton(
                    icon: const Icon(Icons.close, color: AppColors.onSurfaceVariant),
                    onPressed: () => Navigator.of(context).pop(),
                  ),
                ],
              ),

              // Superset A / B tabs
              if (widget.demos.length > 1) ...[
                const SizedBox(height: 12),
                Row(
                  children: List.generate(widget.demos.length, (i) {
                    final selected = i == _selectedDemoIdx;
                    final labelPrefix = i == 0 ? 'A' : 'B';
                    return Expanded(
                      child: Padding(
                        padding: EdgeInsets.only(right: i == 0 ? 8 : 0),
                        child: ChoiceChip(
                          label: Text(
                            '$labelPrefix: ${widget.demos[i].displayName}',
                            overflow: TextOverflow.ellipsis,
                          ),
                          selected: selected,
                          onSelected: (_) {
                            setState(() {
                              _selectedDemoIdx = i;
                              _selectedFrameIdx = 0;
                            });
                          },
                        ),
                      ),
                    );
                  }),
                ),
              ],

              const SizedBox(height: 14),

              // Offline Illustration Frame Viewer
              if (activeFrame != null) ...[
                Container(
                  width: double.infinity,
                  height: 230,
                  decoration: BoxDecoration(
                    color: AppColors.surfaceContainerLowest,
                    borderRadius: BorderRadius.circular(14),
                    border: Border.all(color: AppColors.outlineVariant),
                  ),
                  clipBehavior: Clip.antiAlias,
                  child: Stack(
                    alignment: Alignment.center,
                    children: [
                      Image.asset(
                        activeFrame.assetPath,
                        fit: BoxFit.contain,
                        errorBuilder: (_, _, _) => const Center(
                          child: Icon(
                            Icons.fitness_center_rounded,
                            size: 48,
                            color: AppColors.outline,
                          ),
                        ),
                      ),
                      Positioned(
                        top: 10,
                        right: 10,
                        child: Container(
                          padding: const EdgeInsets.symmetric(
                              horizontal: 8, vertical: 3),
                          decoration: BoxDecoration(
                            color: Colors.black54,
                            borderRadius: BorderRadius.circular(8),
                          ),
                          child: Text(
                            activeFrame.label,
                            style: AppTypography.labelSmall.copyWith(
                              color: AppColors.primary,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
                if (frames.length > 1) ...[
                  const SizedBox(height: 10),
                  Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: List.generate(frames.length, (i) {
                      final isSelected = i == _selectedFrameIdx;
                      return Padding(
                        padding: const EdgeInsets.symmetric(horizontal: 4),
                        child: ChoiceChip(
                          label: Text(frames[i].label),
                          selected: isSelected,
                          onSelected: (_) =>
                              setState(() => _selectedFrameIdx = i),
                        ),
                      );
                    }),
                  ),
                ],
              ] else ...[
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.all(20),
                  decoration: BoxDecoration(
                    color: AppColors.surfaceContainerLowest,
                    borderRadius: BorderRadius.circular(14),
                    border: Border.all(color: AppColors.outlineVariant),
                  ),
                  child: Column(
                    children: [
                      const Icon(
                        Icons.fitness_center_rounded,
                        size: 36,
                        color: AppColors.outline,
                      ),
                      const SizedBox(height: 8),
                      Text(
                        'No visual diagram available for this custom exercise.',
                        textAlign: TextAlign.center,
                        style: AppTypography.bodyMedium.copyWith(
                          color: AppColors.onSurfaceVariant,
                        ),
                      ),
                    ],
                  ),
                ),
              ],

              if (demo != null) ...[
                if (demo.primaryMuscles.isNotEmpty ||
                    demo.secondaryMuscles.isNotEmpty) ...[
                  const SizedBox(height: 16),
                  const Text('TARGET MUSCLES', style: AppTypography.labelSmall),
                  const SizedBox(height: 8),
                  Wrap(
                    spacing: 6,
                    runSpacing: 6,
                    children: [
                      ...demo.primaryMuscles.map(
                        (m) => _MuscleBadge(
                          label: formatMuscleLabel(m),
                          isPrimary: true,
                        ),
                      ),
                      ...demo.secondaryMuscles.map(
                        (m) => _MuscleBadge(
                          label: formatMuscleLabel(m),
                          isPrimary: false,
                        ),
                      ),
                    ],
                  ),
                ],

                if (demo.instructions.isNotEmpty) ...[
                  const SizedBox(height: 18),
                  const Text('EXECUTION', style: AppTypography.labelSmall),
                  const SizedBox(height: 8),
                  ...demo.instructions.asMap().entries.map(
                        (entry) => Padding(
                          padding: const EdgeInsets.only(bottom: 6),
                          child: Row(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                '${entry.key + 1}. ',
                                style: AppTypography.labelSmall.copyWith(
                                  color: AppColors.primary,
                                  fontWeight: FontWeight.bold,
                                ),
                              ),
                              Expanded(
                                child: Text(
                                  entry.value,
                                  style: AppTypography.bodyMedium,
                                ),
                              ),
                            ],
                          ),
                        ),
                      ),
                ],

                if (demo.tips.isNotEmpty) ...[
                  const SizedBox(height: 16),
                  const Text('FORM CUES', style: AppTypography.labelSmall),
                  const SizedBox(height: 8),
                  ...demo.tips.map(
                    (tip) => Padding(
                      padding: const EdgeInsets.only(bottom: 6),
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          const Padding(
                            padding: EdgeInsets.only(top: 5, right: 8),
                            child: Icon(
                              Icons.circle,
                              size: 6,
                              color: AppColors.tertiary,
                            ),
                          ),
                          Expanded(
                            child: Text(
                              tip,
                              style: AppTypography.bodyMedium.copyWith(
                                color: AppColors.onSurfaceVariant,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ],
              ],
            ],
          ),
        );
      },
    );
  }
}

class _MuscleBadge extends StatelessWidget {
  final String label;
  final bool isPrimary;

  const _MuscleBadge({required this.label, required this.isPrimary});

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
      decoration: BoxDecoration(
        color: isPrimary
            ? AppColors.primaryContainer.withValues(alpha: 0.45)
            : AppColors.surfaceContainer,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(
          color: isPrimary
              ? AppColors.primary.withValues(alpha: 0.5)
              : AppColors.outlineVariant,
        ),
      ),
      child: Text(
        label,
        style: AppTypography.labelSmall.copyWith(
          color: isPrimary ? AppColors.primary : AppColors.onSurfaceVariant,
          fontWeight: isPrimary ? FontWeight.bold : FontWeight.normal,
        ),
      ),
    );
  }
}

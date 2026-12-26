part of 'thumb_zone_pad.dart';

class _SupersetRowControl extends StatelessWidget {
  final String badge;
  final String name;
  final double load;
  final int reps;
  final void Function(double delta) onAdjustLoad;
  final void Function(int delta) onAdjustReps;
  final VoidCallback onOpenPlateCalc;

  const _SupersetRowControl({
    required this.badge,
    required this.name,
    required this.load,
    required this.reps,
    required this.onAdjustLoad,
    required this.onAdjustReps,
    required this.onOpenPlateCalc,
  });

  @override
  Widget build(BuildContext context) {
    final loadText = load % 1 == 0 ? load.toInt().toString() : load.toStringAsFixed(1);

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
      decoration: BoxDecoration(
        color: AppColors.surfaceContainer,
        borderRadius: BorderRadius.circular(12),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
                decoration: BoxDecoration(
                  color: AppColors.primary.withValues(alpha: 0.18),
                  borderRadius: BorderRadius.circular(5),
                ),
                child: Text(
                  badge,
                  style: AppTypography.labelSmall.copyWith(
                    color: AppColors.primary,
                    fontWeight: FontWeight.bold,
                    fontSize: 10,
                  ),
                ),
              ),
              const SizedBox(width: 6),
              Expanded(
                child: Text(
                  name,
                  style: AppTypography.labelLarge.copyWith(fontSize: 13),
                  overflow: TextOverflow.ellipsis,
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          Row(
            children: [
              // Load A/B stepper
              Expanded(
                flex: 3,
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  alignment: Alignment.centerLeft,
                  child: Row(
                    children: [
                      _QuickButton(
                        label: '-2.5',
                        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 5),
                        onTap: () => onAdjustLoad(-2.5),
                      ),
                      const SizedBox(width: 6),
                      GestureDetector(
                        onTap: onOpenPlateCalc,
                        child: Text(
                          '$loadText kg',
                          style: AppTypography.titleMedium.copyWith(
                            fontWeight: FontWeight.bold,
                            fontSize: 15,
                          ),
                        ),
                      ),
                      const SizedBox(width: 6),
                      _QuickButton(
                        label: '+2.5',
                        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 5),
                        onTap: () => onAdjustLoad(2.5),
                      ),
                    ],
                  ),
                ),
              ),
              const SizedBox(width: 8),
              // Reps A/B stepper
              Expanded(
                flex: 2,
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  alignment: Alignment.centerRight,
                  child: Row(
                    children: [
                      _QuickButton(
                        label: '-1',
                        padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 5),
                        onTap: () => onAdjustReps(-1),
                      ),
                      const SizedBox(width: 6),
                      Text(
                        '$reps r',
                        style: AppTypography.titleMedium.copyWith(
                          fontWeight: FontWeight.bold,
                          fontSize: 15,
                        ),
                      ),
                      const SizedBox(width: 6),
                      _QuickButton(
                        label: '+1',
                        padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 5),
                        onTap: () => onAdjustReps(1),
                      ),
                    ],
                  ),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _QuickButton extends StatelessWidget {
  final String label;
  final VoidCallback onTap;
  final EdgeInsetsGeometry padding;

  const _QuickButton({
    required this.label,
    required this.onTap,
    this.padding = const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(8),
      child: Container(
        padding: padding,
        decoration: BoxDecoration(
          color: AppColors.surfaceContainerHigh,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(color: AppColors.outlineVariant.withValues(alpha: 0.6)),
        ),
        child: Text(
          label,
          style: AppTypography.labelSmall.copyWith(
            color: AppColors.onBackground,
            fontWeight: FontWeight.w700,
            fontSize: 13,
          ),
        ),
      ),
    );
  }
}

class _RpeChip extends StatelessWidget {
  final double value;
  final bool isSelected;
  final VoidCallback onTap;

  const _RpeChip({
    required this.value,
    required this.isSelected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(8),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
        decoration: BoxDecoration(
          color: isSelected
              ? AppColors.primaryContainer
              : AppColors.surfaceContainerHigh,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(
            color: isSelected ? AppColors.primary : AppColors.outlineVariant.withValues(alpha: 0.5),
          ),
        ),
        child: Text(
          value.toStringAsFixed(value == value.roundToDouble() ? 0 : 1),
          style: AppTypography.labelSmall.copyWith(
            color: isSelected ? AppColors.onBackground : AppColors.onSurfaceVariant,
            fontWeight: isSelected ? FontWeight.w700 : FontWeight.w500,
            fontSize: 12,
          ),
        ),
      ),
    );
  }
}

import 'exercise_demos_data.dart';
import 'routine_model.dart';

export 'exercise_demos_data.dart'
    show ExerciseDemo, ExerciseDemoFrame, kExerciseDemoBySlug;

class ResolvedExerciseDemo {
  final String slug;
  final String displayName;
  final ExerciseDemo? demo;

  const ResolvedExerciseDemo({
    required this.slug,
    required this.displayName,
    required this.demo,
  });

  bool get hasArt => demo != null && demo!.images.isNotEmpty;
}

final _parensRe = RegExp(r'\([^)]*\)');
final _whitespaceRe = RegExp(r'\s+');
final _qualifiersRe = RegExp(
  r'\b(bodyweight|weighted|strict|assisted|paused|tempo|negative|eccentric|explosive|heavy|light|band-assisted|machine-assisted|progression)\b',
  caseSensitive: false,
);
final _splitAlternativesRe = RegExp(r'[/|]|\bor\b', caseSensitive: false);

String? _lookupExactOrAlias(String phrase) {
  if (phrase.isEmpty) return null;
  return kExerciseNameOrAliasToSlug[phrase];
}

String? _lookupWithPlurals(String phrase) {
  if (phrase.isEmpty) return null;
  final direct = _lookupExactOrAlias(phrase);
  if (direct != null) return direct;
  if (phrase.endsWith('es') && phrase.length > 4) {
    final s1 = _lookupExactOrAlias(phrase.substring(0, phrase.length - 1));
    if (s1 != null) return s1;
    final s2 = _lookupExactOrAlias(phrase.substring(0, phrase.length - 2));
    if (s2 != null) return s2;
  } else if (phrase.endsWith('s') && phrase.length > 3) {
    final s1 = _lookupExactOrAlias(phrase.substring(0, phrase.length - 1));
    if (s1 != null) return s1;
  }
  return null;
}

String? _matchSinglePhrase(String raw) {
  final clean = raw.trim().toLowerCase();
  if (clean.isEmpty) return null;

  final direct = _lookupWithPlurals(clean);
  if (direct != null) return direct;

  final withoutParens =
      clean.replaceAll(_parensRe, ' ').replaceAll(_whitespaceRe, ' ').trim();
  if (withoutParens.isNotEmpty && withoutParens != clean) {
    final hit = _lookupWithPlurals(withoutParens);
    if (hit != null) return hit;
  }

  final baseSource = withoutParens.isNotEmpty ? withoutParens : clean;
  final base = baseSource
      .replaceAll(_qualifiersRe, ' ')
      .replaceAll(_whitespaceRe, ' ')
      .trim();
  if (base.isNotEmpty && base != withoutParens && base != clean) {
    return _lookupWithPlurals(base);
  }
  return null;
}

String? resolveCatalogSlugByNameOrAlias(String? name) {
  if (name == null || name.trim().isEmpty) return null;
  final direct = _matchSinglePhrase(name);
  if (direct != null) return direct;

  if (_splitAlternativesRe.hasMatch(name)) {
    for (final part in name.split(_splitAlternativesRe)) {
      final hit = _matchSinglePhrase(part);
      if (hit != null) return hit;
    }
  }
  return null;
}

ResolvedExerciseDemo resolveExerciseDemo({String? slug, String? name}) {
  final cleanSlug = (slug ?? '').trim();
  final cleanName = (name ?? '').trim();

  if (cleanSlug.isNotEmpty &&
      cleanSlug != 'custom' &&
      kExerciseDemoBySlug.containsKey(cleanSlug)) {
    final demo = kExerciseDemoBySlug[cleanSlug]!;
    return ResolvedExerciseDemo(
      slug: cleanSlug,
      displayName: cleanName.isNotEmpty ? cleanName : demo.repdbName,
      demo: demo,
    );
  }

  final matchedSlug = resolveCatalogSlugByNameOrAlias(cleanName);
  if (matchedSlug != null && kExerciseDemoBySlug.containsKey(matchedSlug)) {
    final demo = kExerciseDemoBySlug[matchedSlug]!;
    return ResolvedExerciseDemo(
      slug: matchedSlug,
      displayName: cleanName.isNotEmpty ? cleanName : demo.repdbName,
      demo: demo,
    );
  }

  return ResolvedExerciseDemo(
    slug: cleanSlug.isNotEmpty ? cleanSlug : 'custom',
    displayName: cleanName.isNotEmpty
        ? cleanName
        : (cleanSlug == 'custom' ? 'Custom Exercise' : 'Exercise Demo'),
    demo: null,
  );
}

List<ResolvedExerciseDemo> resolveRoutineExerciseDemos(RoutineExercise ex) {
  if (ex.isSuperset) {
    return [
      resolveExerciseDemo(
        slug: ex.exerciseASlug,
        name: ex.exerciseAName ?? 'Exercise A',
      ),
      resolveExerciseDemo(
        slug: ex.exerciseBSlug,
        name: ex.exerciseBName ?? 'Exercise B',
      ),
    ];
  }
  return [
    resolveExerciseDemo(
      slug: ex.exerciseSlug,
      name: ex.name,
    ),
  ];
}

String formatMuscleLabel(String raw) {
  return raw
      .split('_')
      .where((p) => p.isNotEmpty)
      .map((p) => p[0].toUpperCase() + p.substring(1))
      .join(' ');
}

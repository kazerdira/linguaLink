/// Language utilities for consistent language display with flags
/// Uses emoji flags for a beautiful, cross-platform display

class LanguageUtils {
  LanguageUtils._();

  /// Language data with flags, names, and native names
  static const Map<String, LanguageInfo> languages = {
    // Major Languages
    'en': LanguageInfo('🇬🇧', 'English', 'English', 'en-GB'),
    'en-us': LanguageInfo('🇺🇸', 'English (US)', 'English', 'en-US'),
    'es': LanguageInfo('🇪🇸', 'Spanish', 'Español', 'es-ES'),
    'fr': LanguageInfo('🇫🇷', 'French', 'Français', 'fr-FR'),
    'de': LanguageInfo('🇩🇪', 'German', 'Deutsch', 'de-DE'),
    'it': LanguageInfo('🇮🇹', 'Italian', 'Italiano', 'it-IT'),
    'pt': LanguageInfo('🇵🇹', 'Portuguese', 'Português', 'pt-PT'),
    'pt-br': LanguageInfo('🇧🇷', 'Portuguese (BR)', 'Português', 'pt-BR'),
    'nl': LanguageInfo('🇳🇱', 'Dutch', 'Nederlands', 'nl-NL'),

    // Asian Languages
    'zh': LanguageInfo('🇨🇳', 'Chinese', '中文', 'zh-CN'),
    'zh-tw': LanguageInfo('🇹🇼', 'Chinese (TW)', '繁體中文', 'zh-TW'),
    'ja': LanguageInfo('🇯🇵', 'Japanese', '日本語', 'ja-JP'),
    'ko': LanguageInfo('🇰🇷', 'Korean', '한국어', 'ko-KR'),
    'th': LanguageInfo('🇹🇭', 'Thai', 'ไทย', 'th-TH'),
    'vi': LanguageInfo('🇻🇳', 'Vietnamese', 'Tiếng Việt', 'vi-VN'),
    'id': LanguageInfo('🇮🇩', 'Indonesian', 'Bahasa Indonesia', 'id-ID'),
    'ms': LanguageInfo('🇲🇾', 'Malay', 'Bahasa Melayu', 'ms-MY'),
    'hi': LanguageInfo('🇮🇳', 'Hindi', 'हिन्दी', 'hi-IN'),
    'bn': LanguageInfo('🇧🇩', 'Bengali', 'বাংলা', 'bn-BD'),
    'ta': LanguageInfo('🇮🇳', 'Tamil', 'தமிழ்', 'ta-IN'),
    'tl': LanguageInfo('🇵🇭', 'Tagalog', 'Tagalog', 'tl-PH'),

    // European Languages
    'ru': LanguageInfo('🇷🇺', 'Russian', 'Русский', 'ru-RU'),
    'pl': LanguageInfo('🇵🇱', 'Polish', 'Polski', 'pl-PL'),
    'uk': LanguageInfo('🇺🇦', 'Ukrainian', 'Українська', 'uk-UA'),
    'cs': LanguageInfo('🇨🇿', 'Czech', 'Čeština', 'cs-CZ'),
    'ro': LanguageInfo('🇷🇴', 'Romanian', 'Română', 'ro-RO'),
    'hu': LanguageInfo('🇭🇺', 'Hungarian', 'Magyar', 'hu-HU'),
    'sv': LanguageInfo('🇸🇪', 'Swedish', 'Svenska', 'sv-SE'),
    'no': LanguageInfo('🇳🇴', 'Norwegian', 'Norsk', 'no-NO'),
    'da': LanguageInfo('🇩🇰', 'Danish', 'Dansk', 'da-DK'),
    'fi': LanguageInfo('🇫🇮', 'Finnish', 'Suomi', 'fi-FI'),
    'el': LanguageInfo('🇬🇷', 'Greek', 'Ελληνικά', 'el-GR'),
    'tr': LanguageInfo('🇹🇷', 'Turkish', 'Türkçe', 'tr-TR'),
    'he': LanguageInfo('🇮🇱', 'Hebrew', 'עברית', 'he-IL'),

    // Middle Eastern & African
    'ar': LanguageInfo('🇸🇦', 'Arabic', 'العربية', 'ar-SA'),
    'fa': LanguageInfo('🇮🇷', 'Persian', 'فارسی', 'fa-IR'),
    'sw': LanguageInfo('🇰🇪', 'Swahili', 'Kiswahili', 'sw-KE'),
  };

  /// Get language info for a code, with fallback
  static LanguageInfo getLanguageInfo(String? code) {
    if (code == null || code.isEmpty) {
      return const LanguageInfo('🌐', 'Unknown', 'Unknown', 'unknown');
    }

    // Normalize code
    final normalizedCode = code.toLowerCase().trim();

    // Try exact match first
    if (languages.containsKey(normalizedCode)) {
      return languages[normalizedCode]!;
    }

    // Try base language (e.g., 'en' from 'en-US')
    final baseCode = normalizedCode.split('-').first;
    if (languages.containsKey(baseCode)) {
      return languages[baseCode]!;
    }

    // Return with capitalized code as fallback
    return LanguageInfo(
      '🌐',
      code.toUpperCase(),
      code.toUpperCase(),
      code,
    );
  }

  /// Get just the flag emoji
  static String getFlag(String? code) => getLanguageInfo(code).flag;

  /// Get the English name
  static String getName(String? code) => getLanguageInfo(code).name;

  /// Get the native name
  static String getNativeName(String? code) => getLanguageInfo(code).nativeName;

  /// Get flag with name
  static String getFlagWithName(String? code) {
    final info = getLanguageInfo(code);
    return '${info.flag} ${info.name}';
  }

  /// Get 3-letter uppercase code for compact display
  static String getShortCode(String? code) {
    if (code == null || code.isEmpty) return 'UNK';
    // Map common 2-letter codes to 3-letter codes
    const codeMap = {
      'en': 'ENG',
      'en-us': 'ENG',
      'es': 'ESP',
      'fr': 'FRA',
      'de': 'DEU',
      'it': 'ITA',
      'pt': 'POR',
      'pt-br': 'POR',
      'nl': 'NLD',
      'zh': 'CHN',
      'zh-tw': 'CHN',
      'ja': 'JPN',
      'ko': 'KOR',
      'th': 'THA',
      'vi': 'VIE',
      'id': 'IND',
      'ms': 'MAL',
      'hi': 'HIN',
      'bn': 'BEN',
      'ta': 'TAM',
      'tl': 'TGL',
      'ru': 'RUS',
      'pl': 'POL',
      'uk': 'UKR',
      'cs': 'CZE',
      'ro': 'ROM',
      'hu': 'HUN',
      'sv': 'SWE',
      'no': 'NOR',
      'da': 'DAN',
      'fi': 'FIN',
      'el': 'GRE',
      'tr': 'TUR',
      'he': 'HEB',
      'ar': 'ARA',
      'fa': 'PER',
      'sw': 'SWA',
    };
    final normalizedCode = code.toLowerCase().trim();
    return codeMap[normalizedCode] ??
        code.toUpperCase().substring(0, code.length.clamp(0, 3));
  }

  /// Get star rating for fluency level (1-3 stars)
  static String getStars(String? level) {
    switch (level?.toLowerCase()) {
      case 'advanced':
      case 'native':
        return '★★★';
      case 'intermediate':
        return '★★☆';
      case 'beginner':
      default:
        return '★☆☆';
    }
  }

  /// Get a list of popular languages for selection
  static List<MapEntry<String, LanguageInfo>> getPopularLanguages() {
    const popularCodes = [
      'en',
      'es',
      'fr',
      'de',
      'zh',
      'ja',
      'ko',
      'pt',
      'it',
      'ru',
      'ar',
      'hi'
    ];
    return popularCodes
        .map((code) => MapEntry(code, languages[code]!))
        .toList();
  }

  /// Get all languages sorted by name
  static List<MapEntry<String, LanguageInfo>> getAllLanguagesSorted() {
    final sorted = languages.entries.toList()
      ..sort((a, b) => a.value.name.compareTo(b.value.name));
    return sorted;
  }

  /// Fluency level display helpers
  static const Map<String, FluencyLevelInfo> fluencyLevels = {
    'beginner': FluencyLevelInfo('Beginner', 'A1-A2', '🌱', 0.25),
    'intermediate': FluencyLevelInfo('Intermediate', 'B1-B2', '🌿', 0.5),
    'advanced': FluencyLevelInfo('Advanced', 'C1', '🌳', 0.75),
    'native': FluencyLevelInfo('Native', 'C2', '⭐', 1.0),
  };

  static FluencyLevelInfo getFluencyLevel(String? level) {
    if (level == null) return fluencyLevels['beginner']!;
    return fluencyLevels[level.toLowerCase()] ?? fluencyLevels['beginner']!;
  }
}

/// Language information class
class LanguageInfo {
  final String flag;
  final String name;
  final String nativeName;
  final String locale;

  const LanguageInfo(this.flag, this.name, this.nativeName, this.locale);
}

/// Fluency level information
class FluencyLevelInfo {
  final String label;
  final String cefrLevel;
  final String icon;
  final double progress;

  const FluencyLevelInfo(this.label, this.cefrLevel, this.icon, this.progress);
}

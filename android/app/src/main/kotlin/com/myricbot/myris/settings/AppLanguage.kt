package com.myricbot.myris.settings

/**
 * Languages that ship in this build. English is the source language.
 * Each language is shown by its own name, so it can be found without reading the current language.
 */
enum class AppLanguage(val tag: String, val endonym: String) {
    English("en", "English"),
    Azerbaijani("az", "Azərbaycan dili"),
    Turkish("tr", "Türkçe"),
    Russian("ru", "Русский"),
    ;

    companion object {
        /**
         * Finds the language for a BCP 47 tag or a comma-separated tag list, for example
         * "az-Latn-AZ" or "tr,en". Only the first tag and its language subtag are used.
         */
        fun fromTag(tags: String?): AppLanguage? {
            val language = tags
                ?.substringBefore(',')
                ?.substringBefore('-')
                ?.substringBefore('_')
                ?.trim()
                ?.lowercase()
                .orEmpty()
            if (language.isEmpty()) return null
            return entries.firstOrNull { it.tag == language }
        }
    }
}

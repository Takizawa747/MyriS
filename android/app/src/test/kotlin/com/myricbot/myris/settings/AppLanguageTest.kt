package com.myricbot.myris.settings

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

class AppLanguageTest {

    @Test
    fun englishIsTheSourceLanguage() {
        assertEquals(AppLanguage.English, AppLanguage.entries.first())
    }

    @Test
    fun tagsAndNamesAreUnique() {
        assertEquals(AppLanguage.entries.size, AppLanguage.entries.map { it.tag }.toSet().size)
        assertEquals(AppLanguage.entries.size, AppLanguage.entries.map { it.endonym }.toSet().size)
    }

    @Test
    fun fromTagUsesTheLanguageSubtagOfTheFirstTag() {
        assertEquals(AppLanguage.Azerbaijani, AppLanguage.fromTag("az-Latn-AZ"))
        assertEquals(AppLanguage.Turkish, AppLanguage.fromTag("TR"))
        assertEquals(AppLanguage.Russian, AppLanguage.fromTag("ru_RU"))
        assertEquals(AppLanguage.Turkish, AppLanguage.fromTag("tr,en"))
    }

    @Test
    fun fromTagReturnsNullForUnknownOrEmpty() {
        assertNull(AppLanguage.fromTag(null))
        assertNull(AppLanguage.fromTag(""))
        assertNull(AppLanguage.fromTag("de-DE"))
    }

    @Test
    fun everyLanguageHasStringResources() {
        val res = File("src/main/res")
        assertTrue("Run tests from the app module", res.isDirectory)
        for (language in AppLanguage.entries) {
            val folder = if (language == AppLanguage.English) "values" else "values-${language.tag}"
            assertTrue("Missing $folder/strings.xml", File(res, "$folder/strings.xml").isFile)
        }
    }
}

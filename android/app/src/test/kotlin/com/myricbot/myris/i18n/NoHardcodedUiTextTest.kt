package com.myricbot.myris.i18n

import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

/**
 * Android lint does not see hard-coded text in Compose code, so this test does.
 * User-visible text must come from string resources. A line that really needs a literal
 * (for example a technical value) can end with the comment `i18n-ignore`.
 */
class NoHardcodedUiTextTest {

    private val patterns = listOf(
        Regex("""\bText\(\s*"[^"]*\p{L}"""),
        Regex("""\b(text|title|summary|placeholder|contentDescription)\s*=\s*"[^"]*\p{L}"""),
    )

    @Test
    fun composeCodeHasNoHardcodedText() {
        val sources = File("src/main/kotlin")
        assertTrue("Run tests from the app module", sources.isDirectory)

        val findings = sources.walkTopDown()
            .filter { it.isFile && it.extension == "kt" }
            .flatMap { file ->
                file.readLines().mapIndexedNotNull { index, line ->
                    val hit = !line.contains("i18n-ignore") && patterns.any { it.containsMatchIn(line) }
                    if (hit) "${file.path}:${index + 1}: ${line.trim()}" else null
                }
            }
            .toList()

        assertTrue("Hard-coded UI text found:\n" + findings.joinToString("\n"), findings.isEmpty())
    }
}

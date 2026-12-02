package com.comphone.app

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Test

class GithubUpdateTest {
    private val release = """
        {
          "tag_name": "v0.1.10",
          "assets": [
            {"name": "receive-page.zip", "browser_download_url": "https://example.test/web.zip"},
            {"name": "ComPhone.exe", "browser_download_url": "https://example.test/ComPhone.exe"},
            {"name": "ComPhone.apk", "browser_download_url": "https://example.test/ComPhone.apk"}
          ]
        }
    """.trimIndent()

    @Test
    fun theBoxAddressIsTheGitHubRepository() {
        assertEquals(
            "DitsakornWa/14-comphone-forever",
            GithubUpdate.repoFromPage("https://github.com/DitsakornWa/14-comphone-forever/"),
        )
        assertThrows(IllegalArgumentException::class.java) {
            GithubUpdate.repoFromPage("https://example.com/DitsakornWa/14-comphone-forever")
        }
    }

    @Test
    fun aHigherVersionIsAnUpdate() {
        assertTrue(GithubUpdate.isNewer("0.1.4", "0.1.5"))
        assertTrue(GithubUpdate.isNewer("0.1.4", "v0.1.10"))
        assertFalse(GithubUpdate.isNewer("0.1.4", "0.1.4"))
        assertFalse(GithubUpdate.isNewer("0.1.5", "0.1.4"))
    }

    @Test
    fun theReleaseKeepsTheTwoPrograms() {
        val got = GithubUpdate.parse(release)
        assertEquals("0.1.10", got.version)
        assertEquals("https://example.test/ComPhone.exe", got.exeUrl)
        assertEquals("https://example.test/ComPhone.apk", got.apkUrl)
    }

    @Test
    fun aReleaseWithoutBothProgramsIsRefused() {
        assertThrows(IllegalArgumentException::class.java) {
            GithubUpdate.parse("""{"tag_name":"v0.1.5","assets":[{"name":"ComPhone.exe","browser_download_url":"https://example.test/ComPhone.exe"}]}""")
        }
    }
}

package com.pokemno.client.gamedata

import com.pokemno.client.gamedata.catalog.JsonMergePatch
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Test

class MergePatchTest {

    @Test
    fun rfc7396NestedMergeDeleteAndArrayReplacement() {
        val target = """
            {
              "name": "Placaje",
              "power": 40,
              "meta": {"a": 1, "b": 2},
              "tags": [1, 2, 3]
            }
        """.trimIndent()
        val patch = """
            {
              "power": 50,
              "meta": {"b": null, "c": 3},
              "tags": [9]
            }
        """.trimIndent()

        val merged = Json.parseToJsonElement(JsonMergePatch.applyRaw(target, patch)).jsonObject
        assertEquals("Placaje", merged["name"]!!.jsonPrimitive.content)
        assertEquals(50, merged["power"]!!.jsonPrimitive.content.toInt())

        val meta = merged["meta"]!!.jsonObject
        assertEquals(1, meta["a"]!!.jsonPrimitive.content.toInt())
        assertFalse("Key 'b' should be deleted by null patch", "b" in meta)
        assertEquals(3, meta["c"]!!.jsonPrimitive.content.toInt())

        assertEquals("[9]", merged["tags"].toString())
    }
}

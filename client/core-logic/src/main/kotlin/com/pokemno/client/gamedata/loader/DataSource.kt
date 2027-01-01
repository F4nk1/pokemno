package com.pokemno.client.gamedata.loader

import java.nio.file.Files
import java.nio.file.Path

/**
 * Platform-independent read-only view over the modular data/ directory.
 * Desktop/JVM uses FileSystemDataSource; Android can wrap AssetManager or extracted cache dir.
 */
interface DataSource {
    fun exists(relativePath: String): Boolean
    fun readBytes(relativePath: String): ByteArray
    fun listJsonFiles(relativeDir: String, recursive: Boolean = false): List<String>
}

class FileSystemDataSource(
    private val rootDir: Path,
) : DataSource {

    init {
        require(Files.isDirectory(rootDir)) {
            "DataSource root is not a directory: ${rootDir.toAbsolutePath()}"
        }
    }

    override fun exists(relativePath: String): Boolean =
        Files.exists(resolveSafe(relativePath))

    override fun readBytes(relativePath: String): ByteArray =
        Files.readAllBytes(resolveSafe(relativePath))

    override fun listJsonFiles(relativeDir: String, recursive: Boolean): List<String> {
        val dirPath = resolveSafe(relativeDir)
        if (!Files.isDirectory(dirPath)) return emptyList()
        val stream = if (recursive) Files.walk(dirPath) else Files.list(dirPath)
        return stream.use { paths ->
            paths
                .filter { Files.isRegularFile(it) && it.fileName.toString().lowercase().endsWith(".json") }
                .map { rootDir.relativize(it).toString().replace('\\', '/') }
                .sorted()
                .toList()
        }
    }

    private fun resolveSafe(relativePath: String): Path {
        val normalized = relativePath.trimStart('/')
        return rootDir.resolve(normalized)
    }
}

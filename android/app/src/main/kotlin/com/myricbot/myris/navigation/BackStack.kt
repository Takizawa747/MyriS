package com.myricbot.myris.navigation

/** Screens of the app shell. */
enum class Destination {
    Welcome,
    Settings,
    About,
}

/**
 * An immutable back stack. The first entry is the start destination and is never removed.
 */
data class BackStack(val entries: List<Destination>) {

    init {
        require(entries.isNotEmpty()) { "A back stack needs at least one destination" }
    }

    val current: Destination get() = entries.last()

    val canGoBack: Boolean get() = entries.size > 1

    /** Opens [destination]. Opening the screen that is already on top does nothing. */
    fun push(destination: Destination): BackStack =
        if (destination == current) this else BackStack(entries + destination)

    /** Goes back one screen. The start destination stays. */
    fun pop(): BackStack =
        if (canGoBack) BackStack(entries.dropLast(1)) else this

    fun toNames(): List<String> = entries.map { it.name }

    companion object {
        fun startAt(destination: Destination): BackStack = BackStack(listOf(destination))

        /** Restores a stack saved with [toNames]. Unknown names are dropped. */
        fun fromNames(names: List<String>, fallback: Destination): BackStack {
            val restored = names.mapNotNull { name -> Destination.entries.firstOrNull { it.name == name } }
            return if (restored.isEmpty()) startAt(fallback) else BackStack(restored)
        }
    }
}

# Removes unneeded Qt plugins from an installed package. Used by CMakeLists.txt.
# `app` is the macOS bundle's directory name under `prefix`, else empty.
function(nak_trim prefix plugins app)
    set(removed 0)
    foreach(entry IN LISTS plugins)
        set(name "*")
        if(entry MATCHES "^([^/]+)/(.+)$")
            set(entry "${CMAKE_MATCH_1}")
            set(name "${CMAKE_MATCH_2}")
        endif()
        file(GLOB_RECURSE found LIST_DIRECTORIES false
            "${prefix}/plugins/${entry}/${name}" "${prefix}/bin/${entry}/${name}"
            "${prefix}/${app}/Contents/PlugIns/${entry}/${name}")
        # macOS deployment may put QML debugging plugins flat in PlugIns.
        if(entry STREQUAL "qmltooling")
            file(GLOB flat "${prefix}/${app}/Contents/PlugIns/libqmldbg_*")
            list(APPEND found ${flat})
        endif()
        foreach(path IN LISTS found)
            file(REMOVE "${path}")
            math(EXPR removed "${removed} + 1")
        endforeach()
    endforeach()
    message(STATUS "Trimmed ${removed} Qt plugins")
    # Removing files breaks the bundle's ad-hoc signature.
    if(app AND removed GREATER 0)
        execute_process(COMMAND codesign --force --deep --sign - "${prefix}/${app}" COMMAND_ERROR_IS_FATAL ANY)
    endif()
endfunction()

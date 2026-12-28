# Puts the license notices into the Android or iOS package of starter_app.
set(notice_files
    LICENSE THIRD_PARTY.md licensing/licensing.json licensing/QT-NOTICE.md licensing/REPLACING-QT.md
    licensing/LGPL-3.0-only.txt licensing/GPL-3.0-only.txt third_party/native-app-kit/LICENSE
    third_party/native-app-kit/manifest.json "${CMAKE_CURRENT_BINARY_DIR}/build-info.json")
file(GLOB qt_third_party RELATIVE "${CMAKE_CURRENT_SOURCE_DIR}"
    "${CMAKE_CURRENT_SOURCE_DIR}/licensing/qt-third-party/*")
if(ANDROID)
    # nak_android_package may already have staged a directory with a manifest.
    get_target_property(package_dir starter_app QT_ANDROID_PACKAGE_SOURCE_DIR)
    if(NOT package_dir)
        set(package_dir "${CMAKE_CURRENT_BINARY_DIR}/starter_app-package")
        file(REMOVE_RECURSE "${package_dir}")
        set_target_properties(starter_app PROPERTIES QT_ANDROID_PACKAGE_SOURCE_DIR "${package_dir}")
    endif()
    qt_import_plugins(starter_app EXCLUDE_BY_TYPE qmltooling networkinformation tls)
endif()

foreach(notice IN LISTS notice_files qt_third_party)
    get_filename_component(source "${notice}" ABSOLUTE)
    get_filename_component(name "${notice}" NAME)
    if(notice MATCHES "^third_party/")
        set(name "NativeAppKit-${name}")
    endif()
    set(folder licenses)
    if(notice IN_LIST qt_third_party)
        set(folder licenses/qt-third-party)
    endif()
    if(ANDROID)
        configure_file("${source}" "${package_dir}/assets/${folder}/${name}" COPYONLY)
    else()
        # Xcode keeps file names, so the toolkit's are copied to theirs first.
        set(copy "${CMAKE_CURRENT_BINARY_DIR}/notices/${folder}/${name}")
        configure_file("${source}" "${copy}" COPYONLY)
        target_sources(starter_app PRIVATE "${copy}")
        set_source_files_properties("${copy}" PROPERTIES MACOSX_PACKAGE_LOCATION "Resources/${folder}")
    endif()
endforeach()

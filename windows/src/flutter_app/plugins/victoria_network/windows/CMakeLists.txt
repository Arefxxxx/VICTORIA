cmake_minimum_required(VERSION 3.14)
project(victoria_network_library)

add_library(victoria_network_plugin SHARED
  "victoria_network_plugin.cpp"
  "include/victoria_network/victoria_network_plugin.h"
)
apply_standard_settings(victoria_network_plugin)
set_target_properties(victoria_network_plugin PROPERTIES
  CXX_VISIBILITY_PRESET hidden)
target_compile_definitions(victoria_network_plugin PRIVATE FLUTTER_PLUGIN_EXPORTS)
target_link_libraries(victoria_network_plugin PRIVATE flutter flutter_wrapper_plugin ole32 oleaut32)
target_include_directories(victoria_network_plugin INTERFACE
  "${CMAKE_CURRENT_SOURCE_DIR}/include")

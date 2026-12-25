#pragma once

#include <flutter/plugin_registrar_windows.h>
#include <flutter/method_channel.h>
#include <flutter/standard_method_codec.h>

#include <memory>

namespace victoria_network {

class VictoriaNetworkPlugin {
 public:
  explicit VictoriaNetworkPlugin(flutter::PluginRegistrarWindows* registrar);
  ~VictoriaNetworkPlugin();

  static void RegisterWithRegistrar(flutter::PluginRegistrarWindows* registrar);

  VictoriaNetworkPlugin(const VictoriaNetworkPlugin&) = delete;
  VictoriaNetworkPlugin& operator=(const VictoriaNetworkPlugin&) = delete;

 private:
  void HandleMethodCall(
      const flutter::MethodCall<flutter::EncodableValue>& method_call,
      std::unique_ptr<flutter::MethodResult<flutter::EncodableValue>> result);

  std::unique_ptr<flutter::MethodChannel<flutter::EncodableValue>> channel_;
};

}  // namespace victoria_network

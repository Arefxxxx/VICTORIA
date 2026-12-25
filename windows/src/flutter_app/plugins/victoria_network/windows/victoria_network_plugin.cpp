// VICTORIA Windows native plugin: Dart MethodChannel ("victoria/network")
// served in-process by the C#/.NET native library via COM.
//
// COM hosting: the C# project is published with COM hosting enabled
// (Victoria.WindowsNative.comhost.dll) and registered in CI by the build
// script (`regsvr32 Victoria.WindowsNative.comhost.dll`). CoCreateInstance
// below activates it per call; failure maps to an honest Restricted result
// carrying the HRESULT instead of fabricated data.
#include "include/victoria_network/victoria_network_plugin.h"

#include <combaseapi.h>
#include <oleauto.h>
#include <windows.h>

#include <string>

namespace victoria_network {
namespace {

// INativeNetworkService — must match INativeNetworkService.cs exactly.
struct INativeNetworkService : public IUnknown {
  virtual HRESULT STDMETHODCALLTYPE GetInterfacesJson(BSTR* result) = 0;
  virtual HRESULT STDMETHODCALLTYPE GetAppUsageJson(BSTR* result) = 0;
};
const IID IID_INativeNetworkService = {
    0x7F3A2B14, 0x9E4D, 0x4C1A, {0x8B, 0x5E, 0x2D, 0x6A, 0x91, 0xF0, 0xC3, 0xB7}};
const CLSID CLSID_VictoriaNetworkService = {
    0xB41D8E52, 0x3C7A, 0x4F09, {0xA6, 0xE1, 0x9D, 0x2C, 0x54, 0x07, 0xBE, 0x18}};

using EncodableMap = std::map<flutter::EncodableValue, flutter::EncodableValue>;

flutter::EncodableValue Restricted(const std::string& reason) {
  return flutter::EncodableValue(EncodableMap{
      {flutter::EncodableValue("state"), flutter::EncodableValue("restricted")},
      {flutter::EncodableValue("reason"), flutter::EncodableValue(reason)},
  });
}

std::string BstrToUtf8(BSTR bstr) {
  if (bstr == nullptr) return "";
  const int len = WideCharToMultiByte(CP_UTF8, 0, bstr, -1, nullptr, 0, nullptr, nullptr);
  std::string out(static_cast<size_t>(len > 0 ? len - 1 : 0), '\0');
  if (len > 1) {
    WideCharToMultiByte(CP_UTF8, 0, bstr, -1, out.data(), len, nullptr, nullptr);
  }
  return out;
}

bool CallViaCom(bool interfaces, std::string* json_out, HRESULT* hr_out) {
  HRESULT hr = CoInitializeEx(nullptr, COINIT_MULTITHREADED);
  if (hr == RPC_E_CHANGED_MODE) hr = S_OK;  // already initialised differently
  if (FAILED(hr)) {
    *hr_out = hr;
    return false;
  }
  INativeNetworkService* svc = nullptr;
  hr = CoCreateInstance(CLSID_VictoriaNetworkService, nullptr, CLSCTX_ALL,
                        IID_INativeNetworkService, reinterpret_cast<void**>(&svc));
  if (FAILED(hr) || svc == nullptr) {
    *hr_out = hr;
    CoUninitialize();
    return false;
  }
  BSTR result_bstr = nullptr;
  hr = interfaces ? svc->GetInterfacesJson(&result_bstr)
                  : svc->GetAppUsageJson(&result_bstr);
  if (SUCCEEDED(hr) && result_bstr != nullptr) {
    *json_out = BstrToUtf8(result_bstr);
    SysFreeString(result_bstr);
  }
  svc->Release();
  CoUninitialize();
  *hr_out = hr;
  return SUCCEEDED(hr);
}

std::string JsonStringField(const std::string& json, const std::string& key) {
  const std::string needle = "\"" + key + "\":\"";
  const auto pos = json.find(needle);
  if (pos == std::string::npos) return "";
  const auto start = pos + needle.size();
  const auto end = json.find('"', start);
  if (end == std::string::npos) return "";
  return json.substr(start, end - start);
}

unsigned long long JsonUIntField(const std::string& json, const std::string& key,
                                 size_t from) {
  const std::string needle = "\"" + key + "\":";
  const auto pos = json.find(needle, from);
  if (pos == std::string::npos) return 0;
  return std::stoull(json.substr(pos + needle.size()));
}

// Parses the flat C# JSON array [{name,receivedBytes,sentBytes}, ...]
flutter::EncodableValue ParseInterfacesJson(const std::string& json) {
  flutter::EncodableList rows;
  size_t cursor = 0;
  while (true) {
    const auto obj = json.find("{", cursor);
    if (obj == std::string::npos) break;
    const auto end = json.find("}", obj);
    if (end == std::string::npos) break;
    const std::string chunk = json.substr(obj, end - obj);
    rows.push_back(flutter::EncodableValue(EncodableMap{
        {flutter::EncodableValue("name"),
         flutter::EncodableValue(JsonStringField(chunk, "name"))},
        {flutter::EncodableValue("receivedBytes"),
         flutter::EncodableValue(static_cast<int64_t>(JsonUIntField(chunk, "receivedBytes", 0)))},
        {flutter::EncodableValue("sentBytes"),
         flutter::EncodableValue(static_cast<int64_t>(JsonUIntField(chunk, "sentBytes", 0)))},
    }));
    cursor = end + 1;
  }
  return flutter::EncodableValue(EncodableMap{
      {flutter::EncodableValue("state"), flutter::EncodableValue("supported")},
      {flutter::EncodableValue("value"), flutter::EncodableValue(rows)},
  });
}

}  // namespace

VictoriaNetworkPlugin::VictoriaNetworkPlugin(
    flutter::PluginRegistrarWindows* registrar) {
  channel_ = std::make_unique<flutter::MethodChannel<flutter::EncodableValue>>(
      registrar->messenger(), "victoria/network",
      &flutter::StandardMethodCodec::GetInstance());
  channel_->SetMethodCallHandler(
      [this](const auto& call, auto result) { HandleMethodCall(call, std::move(result)); });
}

VictoriaNetworkPlugin::~VictoriaNetworkPlugin() {
  channel_->SetMethodCallHandler(nullptr);
}

void VictoriaNetworkPlugin::RegisterWithRegistrar(
    flutter::PluginRegistrarWindows* registrar) {
  auto plugin = std::make_unique<VictoriaNetworkPlugin>(registrar);
  registrar->AddPlugin(std::move(plugin));
}

void VictoriaNetworkPlugin::HandleMethodCall(
    const flutter::MethodCall<flutter::EncodableValue>& call,
    std::unique_ptr<flutter::MethodResult<flutter::EncodableValue>> result) {
  const std::string& method = call.method_name();

  if (method == "startMonitoring" || method == "stopMonitoring") {
    // Pull-based sampling from Dart while foreground; nothing to start/stop here.
    result->Success(flutter::EncodableValue(true));
    return;
  }

  if (method == "getInterfaceCounters") {
    std::string json;
    HRESULT hr = S_OK;
    if (!CallViaCom(true, &json, &hr)) {
      result->Success(Restricted("Windows native COM service unavailable (HRESULT " +
                                  std::to_string(static_cast<long>(hr)) + ")."));
      return;
    }
    result->Success(ParseInterfacesJson(json));
    return;
  }

  if (method == "getAppUsage") {
    std::string json;
    HRESULT hr = S_OK;
    if (!CallViaCom(false, &json, &hr)) {
      result->Success(Restricted("Windows native COM service unavailable (HRESULT " +
                                  std::to_string(static_cast<long>(hr)) + ")."));
      return;
    }
    result->Success(Restricted(
        JsonStringField(json, "reason").empty()
            ? "Windows per-application byte accounting is not enabled."
            : JsonStringField(json, "reason")));
    return;
  }

  if (method == "getConnectionSummary") {
    std::string json;
    HRESULT hr = S_OK;
    if (!CallViaCom(true, &json, &hr)) {
      result->Success(Restricted("Windows native COM service unavailable (HRESULT " +
                                  std::to_string(static_cast<long>(hr)) + ")."));
      return;
    }
    const std::string first_name = JsonStringField(json, "name");
    result->Success(flutter::EncodableValue(EncodableMap{
        {flutter::EncodableValue("state"), flutter::EncodableValue("supported")},
        {flutter::EncodableValue("value"),
         flutter::EncodableValue(EncodableMap{
             {flutter::EncodableValue("kind"),
              flutter::EncodableValue(JsonUIntField(json, "type", 0) == 71
                                          ? "wifi"
                                          : (JsonUIntField(json, "type", 0) == 6
                                                 ? "ethernet"
                                                 : "other"))},
             {flutter::EncodableValue("status"),
              flutter::EncodableValue(json.find("{") != std::string::npos
                                          ? "connected"
                                          : "disconnected")},
             {flutter::EncodableValue("name"),
              first_name.empty() ? flutter::EncodableValue()
                                 : flutter::EncodableValue(first_name)},
             {flutter::EncodableValue("linkRateMbps"), flutter::EncodableValue()},
         })},
    }));
    return;
  }

  if (method == "openPermissionSettings") {
    result->Success(Restricted(
        "Windows per-application accounting (ETW) is not enabled; no permission flow exists."));
    return;
  }

  result->NotImplemented();
}

}  // namespace victoria_network

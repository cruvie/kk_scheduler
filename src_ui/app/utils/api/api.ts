import {createConnectTransport} from "@connectrpc/connect-web";
import {authInterceptor} from "./interceptor";

export const transport = createConnectTransport({
    baseUrl: "http://localhost:8667",
    interceptors: [authInterceptor],
});

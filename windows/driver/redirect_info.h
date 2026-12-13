#pragma once
#include "policy.h"

// Local x64 ABI. No pointers, padding, reserved kernel data or credentials.
// Address and destination port use the original socket's network byte order.
typedef struct RX_REDIRECT_INFO {
    RX64 policy;
    RX64 filterId;
    RX32 version;
    RX16 port;
    RX8 family;
    RX8 protocol;
    RX8 address[16];
} RX_REDIRECT_INFO;

package net.routerx.mobile

import android.content.Intent
import android.net.Uri

internal fun validPaymentLink(value:String):Boolean {
    val host=value.removePrefix("https://").substringBefore('/')
    return accountHost(host)!=null && value.startsWith("https://$host/pay/") &&
        value.removePrefix("https://$host/pay/").matches(Regex("[a-zA-Z0-9_-]{16,128}"))
}

internal fun checkoutReturn(intent:Intent?,host:String):Boolean{
    if(intent?.action!=Intent.ACTION_VIEW || accountHost(host)==null)return false
    val value=intent.dataString?:return false
    val prefix="https://$host/payment-return/"
    return value.startsWith(prefix) && value.removePrefix(prefix).matches(
        Regex("[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}"))
}

// No store is enrolled. The distribution adapter receives only a server
// order and cannot report a paid state or grant access to the client.
internal fun interface StoreCheckout { fun present(order:String) }
internal fun launchStorePayment(order:String,store:StoreCheckout?){
    require(order.matches(Regex("[0-9a-f]{64}")))
    requireNotNull(store).present(order)
}

internal fun externalPayment(value:String):Intent{
    require(validPaymentLink(value))
    return Intent(Intent.ACTION_VIEW,Uri.parse(value)).addCategory(Intent.CATEGORY_BROWSABLE)
}

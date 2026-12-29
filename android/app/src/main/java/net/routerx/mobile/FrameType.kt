package net.routerx.mobile

import androidx.compose.material3.Typography
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.font.FontVariation
import androidx.compose.ui.text.ExperimentalTextApi
import androidx.compose.ui.unit.sp

@OptIn(ExperimentalTextApi::class)
private fun family(id:Int) = FontFamily(
    Font(id,weight=FontWeight.Normal,variationSettings=FontVariation.Settings(FontVariation.weight(450))),
    Font(id,weight=FontWeight.Bold,variationSettings=FontVariation.Settings(FontVariation.weight(730)))
)
private val latin = family(R.font.manrope)
private val persian = family(R.font.vazirmatn)

internal fun frameType(fa:Boolean):Typography {
    val family=if(fa) persian else latin
    fun style(size:Int,leading:Int,weight:FontWeight=FontWeight.Normal) =
        TextStyle(fontFamily=family,fontSize=size.sp,lineHeight=leading.sp,fontWeight=weight,letterSpacing=0.sp)
    return Typography(
        headlineMedium=style(28,38,FontWeight.Bold),
        headlineSmall=style(24,34,FontWeight.Bold),
        titleLarge=style(22,32,FontWeight.Bold),
        titleMedium=style(17,25,FontWeight.Bold),
        titleSmall=style(14,22,FontWeight.Bold),
        bodyLarge=style(16,if(fa)28 else 24),
        bodyMedium=style(14,if(fa)25 else 21),
        bodySmall=style(12,if(fa)21 else 18),
        labelLarge=style(14,21,FontWeight.Bold),
        labelMedium=style(12,18,FontWeight.Bold),
        labelSmall=style(11,16,FontWeight.Bold)
    )
}

internal fun reading(value:String,fa:Boolean):String {
    if(!fa || value=="—") return value
    return "\u2066"+value.map { if(it in '0'..'9') '۰'+(it-'0') else it }.joinToString("")+"\u2069"
}

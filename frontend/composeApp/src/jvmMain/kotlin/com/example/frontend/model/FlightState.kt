package com.example.frontend.model

data class FlightState(
    val flights: List<Flight> = emptyList(),
    val searchResults: List<Flight>? = null,
    val isLoading: Boolean = false,
    val error: String? = null,
    val purchaseSuccess: Boolean = false
)

sealed class FlightIntent {
    data object LoadFlights : FlightIntent()
    data class SearchFlights(val destination: String, val date: String) : FlightIntent()
    data class PurchaseTicket(val request: PurchaseRequest) : FlightIntent()
    data object ClearSearch : FlightIntent()
    data object DismissError : FlightIntent()
    data object DismissPurchaseSuccess : FlightIntent()
}

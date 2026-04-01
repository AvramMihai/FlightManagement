package com.example.frontend.store

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.example.frontend.api.FlightApi
import com.example.frontend.model.FlightIntent
import com.example.frontend.model.FlightState
import com.example.frontend.model.PurchaseRequest
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

class FlightStore : ViewModel() {

    private val api = FlightApi()
    private val _state = MutableStateFlow(FlightState())
    val state: StateFlow<FlightState> = _state.asStateFlow()

    init {
        processIntent(FlightIntent.LoadFlights)
    }

    fun processIntent(intent: FlightIntent) {
        when (intent) {
            is FlightIntent.LoadFlights -> loadFlights()
            is FlightIntent.SearchFlights -> searchFlights(intent.destination, intent.date)
            is FlightIntent.PurchaseTicket -> purchaseTicket(intent.request)
            is FlightIntent.ClearSearch -> _state.update { it.copy(searchResults = null) }
            is FlightIntent.DismissError -> _state.update { it.copy(error = null) }
            is FlightIntent.DismissPurchaseSuccess -> _state.update { it.copy(purchaseSuccess = false) }
        }
    }

    private fun loadFlights() {
        viewModelScope.launch {
            _state.update { it.copy(isLoading = true, error = null) }
            try {
                val flights = api.getFlights()
                _state.update { it.copy(flights = flights, isLoading = false) }
            } catch (e: Exception) {
                _state.update { it.copy(isLoading = false, error = e.message ?: "Unknown error") }
            }
        }
    }

    private fun searchFlights(destination: String, date: String) {
        viewModelScope.launch {
            _state.update { it.copy(isLoading = true, error = null) }
            try {
                val results = api.searchFlights(destination, date)
                _state.update { it.copy(searchResults = results, isLoading = false) }
            } catch (e: Exception) {
                _state.update { it.copy(isLoading = false, error = e.message ?: "Unknown error") }
            }
        }
    }

    private fun purchaseTicket(request: PurchaseRequest) {
        viewModelScope.launch {
            _state.update { it.copy(isLoading = true, error = null) }
            try {
                api.purchaseTicket(request)
                _state.update { it.copy(isLoading = false, purchaseSuccess = true) }
                loadFlights()
            } catch (e: Exception) {
                _state.update { it.copy(isLoading = false, error = e.message ?: "Purchase failed") }
            }
        }
    }
}

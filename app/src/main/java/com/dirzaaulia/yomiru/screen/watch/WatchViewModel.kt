package com.dirzaaulia.yomiru.screen.watch

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.dirzaaulia.yomiru.model.WatchCatalogItem
import com.dirzaaulia.yomiru.model.WatchEpisodeItem
import com.dirzaaulia.yomiru.model.WatchFilter
import com.dirzaaulia.yomiru.repository.WatchRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class WatchUiState(
    val selectedFilter: WatchFilter = WatchFilter.ALL,
    val countryCode: String = "ID",
    val items: List<WatchCatalogItem> = emptyList(),
    val isLoading: Boolean = false,
    val errorMessage: String? = null,
    val episodes: List<WatchEpisodeItem> = emptyList(),
    val isLoadingEpisodes: Boolean = false,
)

class WatchViewModel(
    private val repository: WatchRepository,
) : ViewModel() {
    private val initialCountry = repository.detectedCountryCode()
    private val _uiState = MutableStateFlow(WatchUiState(countryCode = initialCountry))
    val uiState: StateFlow<WatchUiState> = _uiState.asStateFlow()

    init {
        loadCatalog(WatchFilter.ALL, initialCountry)
    }

    fun selectFilter(filter: WatchFilter) {
        if (_uiState.value.selectedFilter == filter && _uiState.value.items.isNotEmpty()) return
        loadCatalog(filter, _uiState.value.countryCode)
    }

    fun selectCountry(countryCode: String) {
        val cc = countryCode.trim().uppercase()
        if (_uiState.value.countryCode == cc && _uiState.value.items.isNotEmpty()) return
        loadCatalog(_uiState.value.selectedFilter, cc)
    }

    fun refresh() {
        loadCatalog(_uiState.value.selectedFilter, _uiState.value.countryCode)
    }

    fun loadCatalog(filter: WatchFilter, countryCode: String = _uiState.value.countryCode) {
        _uiState.update {
            it.copy(
                selectedFilter = filter,
                countryCode = countryCode,
                isLoading = true,
                errorMessage = null,
            )
        }
        viewModelScope.launch {
            repository.getCatalog(filter = filter, countryCode = countryCode)
                .onSuccess { list ->
                    _uiState.update { it.copy(items = list, isLoading = false, errorMessage = null) }
                }
                .onFailure { err ->
                    _uiState.update {
                        it.copy(
                            isLoading = false,
                            errorMessage = err.message ?: "Free anime feed is warming up. Please try again shortly.",
                        )
                    }
                }
        }
    }

    fun loadEpisodes(anilistId: Int) {
        _uiState.update { it.copy(isLoadingEpisodes = true, episodes = emptyList()) }
        viewModelScope.launch {
            repository.getEpisodes(anilistId, _uiState.value.countryCode)
                .onSuccess { eps ->
                    _uiState.update { it.copy(episodes = eps, isLoadingEpisodes = false) }
                }
                .onFailure {
                    _uiState.update { it.copy(isLoadingEpisodes = false) }
                }
        }
    }
}

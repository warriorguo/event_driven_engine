import { create } from 'zustand';
import type { LLMSettings, LLMSettingsRequest, TestLLMResponse } from '../types';
import { settingsApi } from '../api/client';

interface SettingsState {
  classifierSpec: string;
  llmSettings: LLMSettings | null;
  loading: boolean;
  error: string | null;

  // Actions
  fetchClassifierSpec: () => Promise<void>;
  updateClassifierSpec: (spec: string) => Promise<void>;
  fetchLLMSettings: () => Promise<void>;
  updateLLMSettings: (data: LLMSettingsRequest) => Promise<void>;
  testLLMConnection: () => Promise<TestLLMResponse>;
  clearError: () => void;
}

export const useSettingsStore = create<SettingsState>((set) => ({
  classifierSpec: '',
  llmSettings: null,
  loading: false,
  error: null,

  fetchClassifierSpec: async () => {
    set({ loading: true, error: null });
    try {
      const response = await settingsApi.getClassifierSpec();
      set({ classifierSpec: response.spec, loading: false });
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
    }
  },

  updateClassifierSpec: async (spec: string) => {
    set({ loading: true, error: null });
    try {
      await settingsApi.updateClassifierSpec(spec);
      set({ classifierSpec: spec, loading: false });
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  fetchLLMSettings: async () => {
    set({ loading: true, error: null });
    try {
      const settings = await settingsApi.getLLMSettings();
      set({ llmSettings: settings, loading: false });
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
    }
  },

  updateLLMSettings: async (data: LLMSettingsRequest) => {
    set({ loading: true, error: null });
    try {
      const settings = await settingsApi.updateLLMSettings(data);
      set({ llmSettings: settings, loading: false });
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  testLLMConnection: async () => {
    set({ loading: true, error: null });
    try {
      const result = await settingsApi.testLLM();
      set({ loading: false });
      return result;
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));

import React from "react";
import { Text, TextInput, TextInputProps, View } from "react-native";

export interface InputProps extends TextInputProps {
  label?: string;
  error?: string | null;
  containerClassName?: string;
}

export function Input({
  label,
  error,
  containerClassName = "",
  className = "",
  ...rest
}: InputProps) {
  return (
    <View className={`w-full ${containerClassName}`}>
      {label ? (
        <Text className="mb-1.5 text-sm font-medium text-slate-700">
          {label}
        </Text>
      ) : null}
      <TextInput
        placeholderTextColor="#94A3B8"
        className={`h-12 w-full rounded-xl border bg-white px-4 text-base text-slate-900 ${
          error ? "border-rose-500" : "border-slate-300"
        } ${className}`}
        {...rest}
      />
      {error ? (
        <Text className="mt-1 text-xs text-rose-600">{error}</Text>
      ) : null}
    </View>
  );
}

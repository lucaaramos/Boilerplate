import React from "react";
import {
  ActivityIndicator,
  Pressable,
  PressableProps,
  Text,
} from "react-native";

export type ButtonVariant = "primary" | "secondary" | "danger" | "ghost";

export interface ButtonProps extends Omit<PressableProps, "children"> {
  title: string;
  variant?: ButtonVariant;
  loading?: boolean;
  className?: string;
}

const containerVariantClasses: Record<ButtonVariant, string> = {
  primary: "bg-indigo-600 active:bg-indigo-700",
  secondary: "bg-slate-200 active:bg-slate-300",
  danger: "bg-rose-600 active:bg-rose-700",
  ghost: "bg-transparent active:bg-slate-100",
};

const textVariantClasses: Record<ButtonVariant, string> = {
  primary: "text-white",
  secondary: "text-slate-900",
  danger: "text-white",
  ghost: "text-indigo-600",
};

export function Button({
  title,
  variant = "primary",
  loading = false,
  disabled = false,
  className = "",
  ...rest
}: ButtonProps) {
  const isDisabled = disabled || loading;

  return (
    <Pressable
      disabled={isDisabled}
      className={`h-12 flex-row items-center justify-center rounded-xl px-4 ${containerVariantClasses[variant]} ${isDisabled ? "opacity-60" : ""} ${className}`}
      {...rest}
    >
      {loading ? (
        <ActivityIndicator
          size="small"
          color={variant === "secondary" || variant === "ghost" ? "#0F172A" : "#FFFFFF"}
        />
      ) : (
        <Text className={`text-base font-semibold ${textVariantClasses[variant]}`}>
          {title}
        </Text>
      )}
    </Pressable>
  );
}

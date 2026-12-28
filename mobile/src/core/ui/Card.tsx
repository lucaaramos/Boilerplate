import React from "react";
import { View, ViewProps } from "react-native";

export interface CardProps extends ViewProps {
  children: React.ReactNode;
  className?: string;
}

export function Card({ children, className = "", ...rest }: CardProps) {
  return (
    <View
      className={`rounded-2xl border border-slate-200 bg-white p-4 shadow-sm ${className}`}
      {...rest}
    >
      {children}
    </View>
  );
}

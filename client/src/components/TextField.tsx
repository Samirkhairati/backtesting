import type { ComponentProps } from 'react'
import type { Control, FieldPath, FieldValues } from 'react-hook-form'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'

export const fieldLabelClass = 'font-mono uppercase text-xs text-muted-foreground'

export function TextField<TValues extends FieldValues, TOutput extends TValues>({
  control,
  name,
  label,
  className,
  ...inputProps
}: Omit<ComponentProps<typeof Input>, 'name'> & {
  control: Control<TValues, unknown, TOutput>
  name: FieldPath<TValues>
  label: string
}) {
  return (
    <FormField
      control={control}
      name={name}
      render={({ field }) => (
        <FormItem className={className}>
          <FormLabel className={fieldLabelClass}>{label}</FormLabel>
          <FormControl>
            <Input {...inputProps} {...field} />
          </FormControl>
          <FormMessage className="font-mono text-xs" />
        </FormItem>
      )}
    />
  )
}

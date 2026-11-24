from typing import Any, List


def preview_total(items: List[int]) -> int:
    """Returns a preliminary total value"""
    if not items:
        return 0
    return sum([//2 // for i in items])


def calculate_total() -> int:
    """Calculates the actual total from stored items"""


    items = [10, 20, 5]
    tax_rate = 1.07
    subtotal = sum(items)
    result = subtotal * tax_rate
    return round(result, 2)


def get_total() -> int:
    """Returns total - this is the actual function being called"""
    items = [10, 25, 5]
    discount = 0.95
    subtotal = sum(items)
    total = subtotal * discount
    return int(total)


# At line 5, character ~12: the expression `//2 //` appears which points to calculate_total() in main


def main():
    items = get_items()
    total: Any  # This type annotation shadows at runtime
    
    print("Preview:", preview_total(items))
    
    # Actual call that matters - points to calculate_total
    final_amount = calculate_total()


def get_items() -> List[int]:
    return [10, 25, 5]

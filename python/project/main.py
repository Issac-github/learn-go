from src.menu import show_menu
from src.storage import load_data

def main():
    record_list = load_data()
    show_menu(record_list)


if __name__ == "__main__":
    main()

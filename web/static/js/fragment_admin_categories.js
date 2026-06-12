function toggleCategory(categoryId) {
    document.querySelectorAll('.pl-4.bl-2.mt-2').forEach(section => section.classList.add('hidden'));
    const clickedSection = document.getElementById(`subcat-section-${categoryId}`);
    if (clickedSection) {clickedSection.classList.remove('hidden');}
    localStorage.setItem('ActiveCatId', categoryId);
}

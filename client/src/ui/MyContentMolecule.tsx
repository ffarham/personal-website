import React, { Dispatch, SetStateAction, useEffect, useState } from "react";
import { ContentMolecule } from "../types/content";
import MyContentAtom from "./MyContentAtom";

interface MyContentMoleculeProps {
    index: number,
    molecule: ContentMolecule;
    searchEmb: number[];
    setHiddenMoleculesArr: Dispatch<SetStateAction<boolean[]>>
};

function MyContentMolecule( props: MyContentMoleculeProps ) {
    const {index, molecule, searchEmb, setHiddenMoleculesArr} = props;

    let initialHiddenAtomsArr: boolean[] = []
    for (let i = 0; i < molecule?.atoms.length; i++) {
        initialHiddenAtomsArr.push(false);
    }

    const [isMoleculeHidden, setIsMoleculeHidden] = useState(false);
    const [hiddenAtomsArr, setHiddenAtomsArr] = useState(initialHiddenAtomsArr);
    
    useEffect(() => {
        const shouldHideMolecule = hiddenAtomsArr.every(value => value === true);
        setIsMoleculeHidden(shouldHideMolecule);
        setHiddenMoleculesArr(prevArr => {
            const newArr = [...prevArr];
            newArr[index] = shouldHideMolecule;
            return newArr;
        });
    }, [hiddenAtomsArr]);

    console.log("Molecule hidden state:", molecule);

    return (
        <div hidden={isMoleculeHidden} className="flex flex-col gap-y-2">
            <div hidden={!(molecule.heading.text || molecule.subheading.text)} className="flex flex-col gap-y-1">
                <span hidden={!molecule.heading.text} className="block text-xs md:text-sm font-semibold">{ molecule.heading.text }</span>
                <p hidden={!molecule.subheading.text} className="text-xs md:text-sm mb-2">{ molecule.subheading.text }</p>
            </div>
            <div className="flex flex-col gap-y-4">
                {molecule.atoms.map((atom, index) => <MyContentAtom key={index} {...{index, atom, searchEmb, setHiddenAtomsArr}}/>)}
            </div>
        </div>
    );
};

export default MyContentMolecule;